package app

import (
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/npcquest"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type npcActor struct {
	questEffect  *scene.Effect
	questKind    ui.MapMarkerKind
	questRefresh float64
	key          sdata.NPCKey
	actor        *scene.CreatureActor
	entity       *game.Entity
	position     remotePosition
	facing       render.V3
	lookAt       render.V3 // direction the NPC turns to while someone talks to it
	talking      bool
	attackSerial uint64
}

// npcTitle is the line under an NPC's name (0x4cc4d0): a SysMsg by NPC
// type, and for merchants by what they sell.
func (a *App) npcTitle(def sdata.NPC) string {
	id := 0
	switch def.Type {
	case 1:
		id = 5154
		switch m := def.MerchantType; {
		case m >= 1 && m <= 5:
			id = 5154 + int(m)
		case m >= 6 && m <= 10:
			id = [...]int{5305, 5362, 5363, 5364, 5418}[m-6]
		case m == 15 || m == 16:
			id = 5512
		case m == 100:
			id = 8010
		case m == 117:
			id = 5419
		}
	case 2, 3, 4, 5:
		id = 5158 + int(def.Type)
	case 6:
		id = 5165
	case 8:
		id = 5166
	case 10:
		id = 5167
	case 11:
		id = 5168
		if m := a.state.MapID; m >= 50 && m <= 52 {
			id = 8009
		}
	case 13:
		id = 5164
	}
	if id == 0 {
		return ""
	}
	return a.tr(id)
}

func (a *App) npcPortrait(def sdata.NPC) *render.Texture {
	portrait := a.assets.Texture(fmt.Sprintf("interface/NpcFace/%d.png", def.Model))
	if portrait == nil {
		portrait = a.assets.Texture("interface/NpcFace/55.png")
	}
	return portrait
}

func (a *App) loadNPCs() {
	if a.npcDefs != nil {
		return
	}
	a.npcDefs = map[sdata.NPCKey]sdata.NPC{}
	b, err := a.arc.ReadFile("Npc/NpcQuest.SData")
	if err == nil {
		var defs map[sdata.NPCKey]sdata.NPC
		defs, err = sdata.ParseNPCs(b)
		if err == nil {
			for key := range defs {
				if npcquest.RetiredType(key.Type) {
					delete(defs, key)
				}
			}
			a.npcDefs = defs
		}
	}
	if err != nil {
		clientlog.Warnf("NpcQuest.SData: %v", err)
	}
}

func (a *App) prepareNPCs() {
	a.loadNPCs()
	if !a.questDataLoaded && a.arc != nil {
		_ = a.loadQuests()
	}
	questBudget := 2
	v := a.wv
	if v.npcs == nil {
		v.npcs = map[uint32]*npcActor{}
	}
	for id := range v.npcs {
		if e := a.state.Entities[id]; e == nil || e.Kind != game.KindNpc {
			delete(v.npcs, id)
		}
	}
	questMarkers := 0
	for _, n := range v.npcs {
		if n.questEffect != nil {
			questMarkers++
		}
	}
	for id, e := range a.state.Entities {
		if e.Kind != game.KindNpc {
			continue
		}
		key := sdata.NPCKey{Type: e.NpcType, ID: e.TypeID}
		cached := v.npcs[id]
		if cached == nil || cached.key != key || cached.entity != e {
			// 0x0E01 carries degrees; the original (Game.exe 0x5659a0) builds the
			// heading (-sin, 0, cos) of angle * pi/180.
			angle := float64(e.Dir) * math.Pi / 180
			cached = &npcActor{key: key, entity: e, facing: render.V3{-float32(math.Sin(angle)), 0, float32(math.Cos(angle))}}
			if def, ok := a.npcDefs[key]; ok {
				var err error
				cached.actor, err = a.buildWorldNPC(def)
				if err != nil {
					clientlog.Warnf("NPC %d (%d/%d): %v", id, key.Type, key.ID, err)
				}
			}
			v.npcs[id] = cached
		}
		if cached.actor == nil {
			continue
		}
		before := cached.position.pos
		initialized := cached.position.initialized
		pos := cached.position.updateNPC(e, a.clock, a.npcDefs[key])
		patrolling := initialized && cached.position.duration > 0 && a.clock < cached.position.start+cached.position.duration
		// Game.exe 0x433420: a moving NPC, and a type 8 guard always, stand
		// on the native ground (terrain, or the dungeon structure).
		if (patrolling || e.Summoned || e.NpcType == 8) && v.world != nil && pos != before {
			pos[1] = v.world.NativeGround(pos[0], pos[2])
			cached.position.pos = pos
		}
		delta := pos.Sub(before)
		delta[1] = 0
		if initialized && delta.Len() > .001 {
			cached.facing = delta.Norm()
		}
		if cached.attackSerial != e.NpcAttackSerial {
			cached.attackSerial = e.NpcAttackSerial
			if target := a.state.Entities[e.NpcAttackTarget]; target != nil {
				dir := render.V3{target.X - pos[0], 0, target.Z - pos[2]}
				if dir.Len() > .001 {
					cached.facing = dir.Norm()
				}
			}
			cached.actor.PlayOnce(cached.actor.AttackAction(0))
		}
		a.turnNPCToTalker(id, e, cached, pos)
		cached.actor.World = render.Basis(pos, cached.facing.Scale(-1), render.V3{0, 1, 0})
		action := 6
		if initialized && delta.Len() > .001 {
			action = 0
			if e.Motion == 1 {
				action = 1
			}
		}
		if err := cached.actor.SetAction(action); err != nil {
			a.assets.Missing[err.Error()] = true
		}
		cached.actor.Update(float32(a.frameDT))
		hadQuestEffect := cached.questEffect != nil
		if hadQuestEffect || questMarkers < 16 {
			a.prepareNPCQuestEffect(cached, e, pos, &questBudget)
			if !hadQuestEffect && cached.questEffect != nil {
				questMarkers++
			} else if hadQuestEffect && cached.questEffect == nil {
				questMarkers--
			}
		}
	}
}

// drawNPCs draws the bodies before every other actor: translucent effects do
// not write depth, so a body drawn after them would paint over them.
func (a *App) drawNPCs() {
	v, s := a.wv, a.scene3d
	frustum := render.ViewFrustum(s.View, s.VisibilityProjection())
	actors, effects := v.crowdCharacters[:0], v.npcDrawEffects[:0]
	for id, cached := range v.npcs {
		if e := a.state.Entities[id]; e == nil || e.Kind != game.KindNpc {
			continue
		}
		if cached == nil || cached.actor == nil || !cached.actor.Visible(frustum, s.ClipPlane) {
			continue
		}
		actors = append(actors, cached.actor.Character)
		if cached.questEffect != nil && !s.Shadow {
			effects = append(effects, cached.questEffect)
		}
	}
	if len(actors) != 0 {
		v.crowdBatch.DrawNPCs(a.skinner, s, actors)
	}
	clear(actors)
	v.crowdCharacters, v.npcDrawEffects = actors[:0], effects
}

// drawNPCQuestEffects draws the quest indicators drawNPCs collected, once the
// depth-writing actors are down.
func (a *App) drawNPCQuestEffects() {
	v := a.wv
	scene.DrawEffects(a.scene3d, v.npcDrawEffects)
	clear(v.npcDrawEffects)
	v.npcDrawEffects = v.npcDrawEffects[:0]
}

func (a *App) prepareNPCQuestEffect(n *npcActor, e *game.Entity, pos render.V3, budget *int) {
	if !a.skillEffectsShown(0) || pos.Sub(a.wv.pos).Len() > 45 {
		n.questEffect = nil
		return
	}
	if a.clock >= n.questRefresh || n.questRefresh == 0 {
		n.questRefresh = a.clock + .25
		kind, ok := a.npcQuestMapKind(e)
		if !ok {
			n.questEffect = nil
			return
		}
		if n.questEffect != nil && n.questKind != kind {
			n.questEffect = nil
		}
		n.questKind = kind
	}
	if n.questEffect == nil || n.questEffect.Done() {
		// A missing/changed mark is checked again before any emitter is created.
		kind, ok := a.npcQuestMapKind(e)
		if !ok || *budget <= 0 {
			return
		}
		n.questKind = kind
		sequence := 0
		if kind == ui.MapQuestEnd {
			sequence = 1
		}
		if slot, ok := a.selfSlot(); ok && slot.Race >= 2 {
			sequence += 2
		}
		*budget--
		n.questEffect = a.loadSkillEffect("Effect/Quest.EFT", sequence)
		if n.questEffect == nil {
			return
		}
	}
	anchor := pos.Add(render.V3{0, 2.5, 0})
	if crown, ok := n.actor.NameAnchor(); ok {
		anchor = crown.Add(render.V3{0, .6, 0})
	}
	matrix := render.Identity()
	matrix[12], matrix[13], matrix[14] = anchor[0], anchor[1], anchor[2]
	n.questEffect.SetTransform(matrix)
	n.questEffect.Update(float32(a.frameDT))
}
