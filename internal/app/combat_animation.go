package app

import (
	"math/rand/v2"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func (a *App) playerActor(id uint32) *scene.Character {
	if a.wv == nil {
		return nil
	}
	if id == a.state.SelfID {
		return a.wv.self
	}
	if actor := a.wv.actors[id]; actor != nil {
		return actor.character
	}
	return nil
}

func (a *App) playerWeapon(id uint32) uint8 {
	if id == a.state.SelfID {
		return a.state.Inventory[[2]uint8{0, 5}].Type
	}
	if e := a.state.Entities[id]; e != nil && e.Shape != nil {
		return e.Shape.Equipment[5][0]
	}
	return 0
}

// confirmedAnimation presents network outcomes; it never changes health.
func (a *App) confirmedAnimation(p []byte) {
	op := proto.Op(p)
	v := a.wv
	if v == nil {
		return
	}
	// The server's stand-up echo comes just before the damage that caused it.
	// The hit itself is shown at its impact, so the seated character is stood
	// up as the damage packet arrives, before the stand-up clip shows.
	switch op {
	case proto.MobAttackCharacter, proto.CharacterUserAutoAttack:
		if r := a.state.LastAttack; r.HP > 0 || r.SP > 0 || r.MP > 0 {
			a.playerActor(r.Target).StandAtOnce()
		}
	case proto.SkillUse, proto.SkillUserDrain:
		if r := a.state.LastSkill; r.HP > 0 || r.SP > 0 || r.MP > 0 {
			a.playerActor(r.Target).StandAtOnce()
		}
	case proto.MapNpcAttackPlayer:
		if hit, err := proto.DecodeNpcAttack(p); err == nil && hit.HP > 0 {
			a.playerActor(hit.Target).StandAtOnce()
		}
	}
	switch op {
	case proto.ChangeAppearance:
		// 0x56b840: ch_maready02.wav (range 10) and effect type 209
		// (DA_target_commercialB.EFT) on the character that changed.
		if m, err := proto.DecodeAppearanceChange(p); err == nil {
			a.appearanceChanged(m.ID)
		}
	case proto.CharacterMotion:
		m := a.state.LastMotion
		if m.ID == a.state.SelfID && (m.Motion == proto.MotionSitDown || m.Motion == proto.MotionStandUp) {
			v.sitPending = false
			if m.Motion == proto.MotionStandUp && a.relog.active {
				a.cancelRelog()
			}
		}
		if m.Motion == proto.MotionSitDown || m.Motion == proto.MotionStandUp {
			// A skill that stood the character up is already being shown
			// (predicted): the stand-up clip must not replace it.
			actor := a.playerActor(m.ID)
			acting := m.Motion == proto.MotionStandUp && actor != nil && actor.ActionActive() && !actor.PlayingAction(10)
			if actor != nil && !acting && !actor.PlayingAction(8) {
				action := 10
				if m.Motion == proto.MotionStandUp {
					action = 11
				}
				actor.PlayAction(action, false)
			}
		}
	case proto.SkillCastStarted:
		r := a.state.LastCast
		// The server may require preparation even when local SData says
		// instant. Its cast-start supersedes the predicted release and clock.
		if r.Source == a.state.SelfID {
			v.requestedSkill = nil
			v.requestedSkills = nil
		}

		if actor := a.playerActor(r.Source); actor != nil {
			a.loadSkills()
			d, _ := a.skillDefinition(r.ID, r.Level)
			a.faceSkillTarget(r.Source, r.Target)
			actor.PlayCast(scene.SkillCastAction(d.Animation, d.Effect), float32(d.ReadyTime)*.25)
		}
	case proto.GXSkillFailure:
		r := a.state.LastSkillFailure
		if (r.Message == proto.MsgCannotUseSkill || r.Message == 12061) && a.state.LastCast.Source == a.state.SelfID &&
			a.state.LastCast.ID == r.Skill && v.self != nil {
			v.self.CancelCast()
		}
	case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		r := a.state.LastSkill
		if r.Source == a.state.SelfID && a.state.Self.Mounted {
			return
		}
		if r.Source == a.state.SelfID && r.Result <= 4 && !(r.Result == 3 && r.Target == 0) {
			a.confirmSkillStop(r.Target)
		}
		if prediction, current := a.takeInstantPrediction(r); prediction != nil {
			if current {
				v.requestedSkill = nil
				if r.Result > 4 || r.Result == 3 && r.Target == 0 {
					v.releaseSkillAction()
				}
			}
			return
		}
		predicted := a.matchingRequestedSkill(r)
		if r.Source == a.state.SelfID && v.requestedSkill != nil && !predicted {
			// An older area/multi-hit reply cannot replace a newer predicted combo.
			return
		}
		if r.Source == a.state.SelfID {
			v.requestedSkill = nil
		}
		if predicted {
			if r.Result > 4 || r.Result == 3 && r.Target == 0 {
				a.wv.releaseSkillAction()
			} else {
				return
			}
		}
		if actor := a.playerActor(r.Source); actor != nil {
			actor.CancelCast()
		}
		if r.Result > 4 || r.Result == 3 && r.Target == 0 {
			return
		}
		if actor := a.playerActor(r.Source); actor != nil {
			a.loadSkills()
			d, ok := a.skillDefs[sdata.SkillKey{ID: r.ID, Level: r.Level}]
			if !ok {
				return
			}
			if r.ID == 56 && v.dashes[r.Source].Source != 0 {
				return
			}
			weapon := a.playerWeapon(r.Source)
			a.faceSkillTarget(r.Source, r.Target)
			a.attackVariant++
			actor.PlaySkillAction(r.ID, scene.SkillAction(d.Animation, d.Attack, d.Effect, weapon, a.attackVariant))
		}
	case proto.CharacterMove:
		if actor := a.playerActor(proto.NewReader(p).U32()); actor != nil {
			if move, err := proto.DecodeUserMove(p); err == nil && proto.CastInterruptingMotion(move.Motion) {
				actor.CancelCast()
			}
			if move, err := proto.DecodeUserMove(p); err == nil && move.Motion&0x3f != 0 {
				cancelGesture(actor)
			}
		}
	case proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		if hit, err := proto.DecodeNpcAttack(p); err == nil {
			a.showCombatNumber(hit.Target, hit.HP, false, false, combatDamage)
		}
	case proto.MobEnter, proto.GXMobEnter:
		a.trackMob(a.state.Entities[proto.NewReader(p).U32()])
	case proto.MobMove, proto.GXMobMove, proto.MobSpeed, proto.TargetMobGetState:
		if mob := a.trackMob(a.state.Entities[proto.NewReader(p).U32()]); mob != nil {
			a.updateMobPosition(mob)
		}
	case proto.MobLeave:
		id := proto.NewReader(p).U32()
		if mob := v.mobs[id]; mob != nil {
			a.finishMobAttack(mob)
			delete(v.mobs, id)
		}
	case proto.MobDeath:
		if mob := a.trackMob(a.state.Entities[proto.NewReader(p).U32()]); mob != nil {
			a.noticeMobDeath(mob)
		}
	case proto.MobAttackCharacter:
		a.startMobBasicAttack(a.state.LastAttack)
	case proto.CharacterMobAutoAttack, proto.CharacterUserAutoAttack:
		result := a.state.LastAttack
		if a.state.SelfID != 0 && result.Source == a.state.SelfID {
			a.markCombatAction()
			// Apply a swing already in flight after disengaging without
			// replacing the current pose or pausing ongoing movement.
			if (v.travel || v.moving) && v.approachTarget == 0 && !v.attackSent {
				a.deliverAttackResult(result, nil, "", "", true)
				return
			}
		}
		ranged := false
		if actor := a.playerActor(result.Source); actor != nil {
			if result.Result == 1 || rand.IntN(10) < 3 {
				a.playCharacterVoice(result.Source, voiceAttack)
			}
			typ := a.playerWeapon(result.Source)
			if result.Source == a.state.SelfID {
				a.confirmAttackStop()
				a.faceSkillTarget(result.Source, result.Target)
			}
			a.attackVariant++
			if !a.playFormAttack(result.Source, 0) && actor.PlayBasicAttack(typ, a.attackVariant) {
				ranged = a.startPhysicalProjectile(result, typ, actor)
				if ranged {
					// The string/shot cue follows the animation, not the missile's release,
					// so a replaced action or a fast attack speed cannot swallow it.
					a.wv.physicalProjectiles[len(a.wv.physicalProjectiles)-1].swingQueued = true
				}
				a.queueAttackSounds(result, typ, actor, ranged)
			}
		}
		if !ranged {
			a.deliverAttackResult(result, a.playerActor(result.Source), "", "", true)
		}
	case proto.CharacterDeath:
		a.noticeCharacterDeath(p)
	case proto.CharacterResurrect:
		id := proto.NewReader(p).U32()
		delete(v.deathWaits, id)
		if c := a.playerActor(id); c != nil {
			c.ReleaseAction()
		}
	}
}

func (a *App) faceSkillTarget(source, target uint32) {
	if a.wv == nil || source == target {
		return
	}
	goal, ok := a.effectPosition(target)
	if !ok {
		return
	}
	if source == a.state.SelfID {
		dir := goal.Sub(a.wv.pos)
		dir[1] = 0
		if dir.Len() > .001 {
			a.wv.faceCombatTarget(dir.Norm())
		}
	} else if actor := a.wv.actors[source]; actor != nil && actor.character != nil {
		pos := a.visualEntityPosition(actor.entity)
		dir := goal.Sub(pos)
		dir[1] = 0
		if dir.Len() > .001 {
			actor.facing = dir.Norm()
		}
	}
}

// Facing is predicted on input, before any attack/cast confirmation. Publish
// the stationary direction before the action so peers see the same heading.
func (a *App) faceRequestedTarget(target uint32) bool {
	if a.wv == nil {
		return true
	}
	previous := a.wv.facing
	a.faceSkillTarget(a.state.SelfID, target)
	if a.world != nil && previous.Sub(a.wv.facing).Len() > .0001 {
		if err := a.world.Send(a.wv.movePacket(0)); err != nil {
			a.backToLoginID(12034)
			return false
		}
	}
	return true
}

type mobAttackImpact struct {
	result  proto.AttackResult
	target  *game.Entity
	contact float32
}

func (a *App) startMobBasicAttack(result proto.AttackResult) {
	impact := mobAttackImpact{result: result, target: a.state.Entities[result.Target]}
	if mob := a.trackMob(a.state.Entities[result.Source]); mob != nil && !mob.entity.Dead {
		a.loadMobActor(mob)
		if mob.actor != nil {
			action := mob.actor.BasicAttackAction()
			if a.playMobAttack(mob, result.Target, action) ||
				action == 3 && mob.actor.Definition.AttackAnimations[0] == 1 && a.playMobAttack(mob, result.Target, 2) {
				if impact.contact = mob.actor.AttackContactTime(); impact.contact > 0 {
					mob.attackImpact = &impact
					return
				}
			}
		}
	}
	a.presentMobAttack(impact)
}

func (a *App) playMobAttack(m *mobActor, target uint32, action int) bool {
	a.finishMobAttack(m)
	if !m.actor.PlayOnce(action) {
		return false
	}
	m.attackTarget = target
	a.playSound(m.actor.Sound(action-2), m.pos[0], m.pos[2])
	return true
}

func (a *App) finishMobAttack(m *mobActor) {
	if impact := m.attackImpact; impact != nil {
		m.attackImpact = nil
		a.presentMobAttack(*impact)
		a.landDeath(impact.result.Target, 0)
	}
}

func (a *App) presentMobAttack(impact mobAttackImpact) {
	r := impact.result
	if r.Target != a.state.SelfID && a.state.Entities[r.Target] != impact.target {
		return
	}
	a.playMobHitSound(r.Target, r.Result)
	a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
	if a.criticalShakes(r) {
		a.cameraShake(.2)
	}
	a.showCombatNumber(r.Target, r.HP, r.Result == 1, r.Result == 3, combatDamage)
	a.showPoolDamage(r.Target, r.HP, r.SP, r.MP, r.Result == 1)
}

func (a *App) reactToMobHit(m *mobActor) {
	if m != nil && m.actor != nil && !m.entity.Dead && a.state.Entities[m.entity.ID] == m.entity && m.locomotionAction(a.clock) == 6 {
		m.actor.PlayOnce(7)
	}
}

// deliverAttackResult mirrors Game.exe 0x418030/0x41b300: the confirmed blow is
// stored on the attacker and applied when the swing crosses its contact
// marker. The number, the pain voice and the target's hit reaction all happen
// there. With two markers the damage is split in halves (first gets the
// larger share), one application per marker. Without a marker it applies now.
func (a *App) deliverAttackResult(result proto.AttackResult, actor *scene.Character, hitSound, firstHitSound string, shake bool) {
	v := a.wv
	target := a.state.Entities[result.Target]
	attacker := uint32(0)
	if actor != nil {
		attacker = result.Source
	}
	apply := func(hp, sp, mp uint16, first bool) func() {
		return func() {
			if result.Target != a.state.SelfID && a.state.Entities[result.Target] != target {
				return
			}
			if shake && a.criticalShakes(result) {
				a.cameraShake(.2)
			}
			// 0x418030 does not look at the amount: every contact of a hit or
			// critical plays the impact (0x410250) and the hurt reaction
			// (0x40ff40). The HP number appears when HP is not zero, or when
			// HP, SP and MP all are (0x418ad5), so the lighter half of a
			// split 1 shows "0".
			if result.Result <= 1 {
				a.playEntitySound(result.Target, hitSound)
				if first {
					a.playEntitySound(result.Target, firstHitSound)
				}
				a.playCharacterDamageVoice(result.Target, result.Result, max(hp, 1))
				a.reactToMobHit(v.mobs[result.Target])
			}
			if hp > 0 || sp == 0 && mp == 0 {
				a.showBlowNumber(result.Target, hp, result.Result == 1, result.Result == 3)
			}
			a.showPoolDamage(result.Target, hp, sp, mp, result.Result == 1)
			a.landDeath(result.Target, attacker)
		}
	}
	if actor != nil && len(v.pendingNumbers) < 62 {
		first, second := actor.ContactTimes()
		switch {
		case first > 0 && second > first && second > actor.Time:
			// 0x41b7e1: HP, SP and MP each split, the first contact taking the larger half.
			half, spHalf, mpHalf := result.HP/2, result.SP/2, result.MP/2
			firstPending := first > actor.Time
			firstContact := apply(result.HP-half, result.SP-spHalf, result.MP-mpHalf, true)
			if firstPending {
				v.pendingNumbers = append(v.pendingNumbers, pendingNumber{actionClock{actor, actor.ActionID(), first}, result.Target, result.HP - half, firstContact})
			} else {
				firstContact()
			}
			v.pendingNumbers = append(v.pendingNumbers, pendingNumber{actionClock{actor, actor.ActionID(), second}, result.Target, half, apply(half, spHalf, mpHalf, false)})
			return
		case first > actor.Time:
			v.pendingNumbers = append(v.pendingNumbers, pendingNumber{actionClock{actor, actor.ActionID(), first}, result.Target, result.HP, apply(result.HP, result.SP, result.MP, true)})
			return
		}
	}
	apply(result.HP, result.SP, result.MP, true)()
}
