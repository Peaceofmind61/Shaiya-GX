package world

import (
	"context"
	"errors"
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/skilltiming"
	"net"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/config"
	"github.com/Spelunkern/Shaiya-GX/server/internal/crypto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/logx"
	"github.com/Spelunkern/Shaiya-GX/server/internal/netx"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
	"github.com/Spelunkern/Shaiya-GX/server/internal/session"
)

var errSessionRevoked = errors.New("session authorization revoked")

const (
	loopTick          = 100 * time.Millisecond
	recoveryInterval  = 5 * time.Second
	characterListSize = MaxCharacterSlots
)

// Session is one client connection. Its loop owns its fields under stateMu.
// A paired trade may also update them while holding both sessions' state locks.
type Session struct {
	look              equipmentLook
	gmForced          bool      // a GM's /asummon is moving this user: no party or guild instance redirection
	assisted          [3]uint32 // HP, SP, MP of the last hit after Health Assistant
	targetElementSent [2]uint32 // mob id and defensive element last sent
	targetHealthSent  [3]uint32 // user, HP and maximum last told for the selected user
	chaosSquare       [2]uint8  // bag and slot of the open Chaotic Square
	chaosSquareUID    int64     // the item that was opened there
	moveRune          *movementRuneCast
	teleportRune      *teleportRuneCast
	traps             []placedTrap
	nextTrapAt        time.Time
	economy           *netx.RateLimiter
	awaitingMapLoad   bool
	loadingUntil      time.Time // the client's loading screen is up
	arrivalUntil      time.Time // hidden after a map transfer, until it loads
	gmMapLanding      gmMapLanding
	gmPortalBlocked   bool
	inputReads        *netx.RateLimiter
	lastInputTick     time.Time
	persistenceFailed bool
	operation         *inventoryOperation
	inputFrames       *netx.RateLimiter
	inputBytes        *netx.RateLimiter
	stateMu           sync.Mutex
	shop              myShop // the personal market this character sets up
	effectWatchID     uint32
	effectWatchKind   uint8
	effectWatchAt     time.Time
	effectWatchHash   [32]byte
	speedKnown        bool
	lastSpeeds        playerSpeeds
	movement          playerMovement
	questNPCCatalog   questNPCCatalogState
	questMobCatalog   questMobCatalogState
	gmTurbo           bool
	gmImmune          bool
	gmConcealed       bool
	gmAutoCure        bool
	gmAutoCureAt      time.Time
	lastGMModeAt      time.Time
	elements          elementRuntime
	socialChecked     time.Time
	socialReloadAt    time.Time
	socialFriends     []db.SocialContact
	socialRefresh     atomic.Bool
	conn              net.Conn
	out               *connWriter
	log               *logx.Tag
	logger            *logx.Logger

	aesRecv, aesSend *crypto.AESCTR
	expanded         bool

	accountID         uint32
	sessionID         int64
	credentialVersion int64
	authorizationAt   time.Time
	account           db.Account
	faction           uint8
	isAdmin           bool
	isTester          bool // see tester.go

	characters []db.Character
	logoutAt   time.Time // pending 0x0107, see requestLogout
	char       *db.Character
	items      []db.Item
	stored     []db.Item
	skills     []db.CharacterSkill
	quickSlots []db.QuickSlot
	points     uint32
	player     *ConnectedPlayer

	itemCooldowns        map[uint8]time.Time
	skillCooldowns       map[uint16]time.Time
	buffs                []ActiveBuff
	cast                 *pendingCast
	mounted              bool
	mountItemUID         int64
	dead                 bool
	deathLoss            int // CUser::Death exp-loss percent, kept until revive
	statusItemProtection uint16
	rebirthAt            time.Time // UpdateRebirth deadline while dead
	rebirthParty         bool      // 0x0553 mode 3 waiting for the party leader

	autoAttack       bool
	autoAttackTarget uint32
	autoAttackUser   bool          // the target is a user (0x0502), else a mob
	damageLedger     []damageEntry // CDamage: HP damage taken per attacker since the last death
	duelDeathMark    bool          // the last death was a lost duel (m_nVehicleStatus -1)
	itemAttacking    bool          // m_bItemAttack: casting gem skills
	lastSkillID      uint16
	lastSkillAt      time.Time
	pendingSkill     *pendingSkillUse
	gmGRBGuild       uint32 // guild whose ranking participation this GM started
	dash             *proto.SkillDash
	lastActionAt     time.Time
	clipFloorAt      time.Time     // the lastActionAt the floor below belongs to
	clipFloor        time.Duration // own animation of the last skill
	attackMoveUntil  time.Time

	nextBasicAttackAt time.Time

	positionDirty        bool
	lastPositionSave     time.Time
	lastRegenAt          time.Time
	pings                bool // the client probes latency every second in the world
	lastQuestCheck       time.Time
	lastWeather          uint8
	weatherOverride      uint8
	weatherOverrideUntil time.Time
	weatherCheck         time.Time
	usingNpc             uint32
	auctionContact       bool
	quests               []*activeQuest
	finishedQuests       []db.FinishedQuest
	lastQuestItem        questItemUse
	regenMode            int // CUser +0x1274: 0 sitting, 1 standing, 2 in combat (next tick's recovery)
	lastCombatAt         time.Time
	teleportStone        db.Item
	teleportCast         *teleportStoneCast
	summonCastEnd        time.Time
	summonItem           int64     // the summon rune, taken when the cast completes
	shoutReadyAt         time.Time // 0x1107 cooldown (CUser +0x5848)
	tradeReadyAt         time.Time // 0x1103 trade chat cooldown
	returnAt             time.Time // 0x0556 pending move (CUser +0x581c, type 0)
}

func acquireAccount(uid uint32, id int64) bool {
	realm.activeAccountsMu.Lock()
	if realm.activeAccounts[uid] {
		realm.activeAccountsMu.Unlock()
		return false
	}
	realm.activeAccounts[uid] = true
	realm.activeAccountsMu.Unlock()
	ok, err := db.AcquireAccount(uid, id)
	if err != nil || !ok {
		realm.activeAccountsMu.Lock()
		delete(realm.activeAccounts, uid)
		realm.activeAccountsMu.Unlock()
		storageFailure(err)
		return false
	}
	return true
}
func releaseAccount(uid uint32, id int64) {
	if err := db.ReleaseAccount(uid, id); err != nil {
		storageFailure(err)
		db.RetryAccountRelease(uid, id)
	}
	realm.activeAccountsMu.Lock()
	delete(realm.activeAccounts, uid)
	realm.activeAccountsMu.Unlock()
}

// Serve owns the client connection and its character through the final save.
func Serve(ctx context.Context, conn net.Conn, logger *logx.Logger, log *logx.Tag) error {
	policy, err := config.Network("world")
	if err != nil {
		return err
	}
	s := &Session{economy: netx.NewRateLimiter(1, policy.Economy, time.Second), inputReads: netx.NewRateLimiter(1, policy.InputFrames*4, time.Second), inputFrames: netx.NewRateLimiter(1, policy.InputFrames, time.Second), inputBytes: netx.NewRateLimiter(1, policy.InputBytes, time.Second), conn: conn, out: &connWriter{conn: conn, queued: netx.NewWriter(conn, policy.OutputPackets, policy.OutputBytes)}, log: log, logger: logger,
		faction:       FactionNone,
		itemCooldowns: map[uint8]time.Time{}, skillCooldowns: map[uint16]time.Time{},
		lastPositionSave: time.Now(), lastRegenAt: time.Now()}
	defer s.out.queued.Close()
	defer s.close()
	log.Printf("GX Server World client connected")
	err = s.serve(ctx)
	if !errors.Is(err, errSessionRevoked) {
		s.holdDisconnected(ctx, time.Now().Add(disconnectDelay))
	}
	return err
}

func (s *Session) serve(ctx context.Context) error {
	conn := s.conn
	handshakeDeadline := time.Now().Add(30 * time.Second)
	var frames netx.Frames
	buf := make([]byte, 4096)
	heard := time.Now()
	for {
		if s.aesRecv == nil && time.Now().After(handshakeDeadline) {
			return fmt.Errorf("world handshake timed out")
		}
		s.stateMu.Lock()
		wake := s.nextWake()
		s.stateMu.Unlock()
		deadline := time.Now().Add(wake)
		if s.aesRecv == nil && handshakeDeadline.Before(deadline) {
			deadline = handshakeDeadline
		}
		if err := conn.SetReadDeadline(deadline); err != nil {
			return err
		}
		n, err := conn.Read(buf)
		if n > 0 {
			heard = time.Now()
		}
		// Only our own deadline is a tick. A connection TCP gave up on also
		// reports Timeout() (ETIMEDOUT) and must end the session.
		if err != nil && !errors.Is(err, os.ErrDeadlineExceeded) {
			if n > 0 && ctx.Err() == nil {
				if err := s.processInput(n, buf, &frames); err != nil {
					return err
				}
			}
			s.log.Printf("GX Server World client disconnected")
			return nil
		}
		if err := s.processInput(n, buf, &frames); err != nil {
			return err
		}
		s.stateMu.Lock()
		silent := s.silent(time.Since(heard))
		s.stateMu.Unlock()
		if silent {
			s.log.Printf("GX Server World client silent for %s; disconnecting", silenceLimit)
			return nil
		}
	}
}

// silenceLimit is how long a pinging client in the world may send nothing. A
// link lost behind a router or proxy can stay open for hours and keep the
// account in game.
const silenceLimit = 90 * time.Second

// silent reports a dead client. Clients without the ping, and character
// selection, rely on TCP alone.
func (s *Session) silent(quiet time.Duration) bool {
	return s.pings && s.char != nil && quiet > silenceLimit
}

// processInput never holds the session lock while waiting for socket input.
func (s *Session) processInput(n int, buf []byte, frames *netx.Frames) error {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	defer s.publishItems()
	if s.accountID != 0 && time.Now().After(s.authorizationAt) {
		a, err := db.AccountByUID(int32(s.accountID))
		if err != nil || !db.CanPlay(int32(a.Status)) || a.Admin != s.isAdmin || a.CredentialVersion != s.credentialVersion {
			return errSessionRevoked
		}
		s.authorizationAt = time.Now().Add(30 * time.Second)
	}
	if n == 0 {
		s.tick(true)
		s.lastInputTick = time.Now()
		return nil
	}
	if s.inputReads != nil && !s.inputReads.Allow("") {
		return fmt.Errorf("world fragmented input budget exceeded")
	}
	if s.inputBytes != nil && !s.inputBytes.AllowN("", n) {
		return fmt.Errorf("world input byte budget exceeded")
	}
	list, ok := frames.Push(buf[:n])
	if !ok {
		return fmt.Errorf("malformed world frame")
	}
	if len(list) > 0 && s.inputFrames != nil && !s.inputFrames.AllowN("", len(list)) {
		return fmt.Errorf("world input packet budget exceeded")
	}
	// Complete commands remain responsive; partial TCP frames cannot trigger
	// expensive simulation work on every byte or starve the idle timeline.
	if len(list) > 0 || time.Since(s.lastInputTick) >= loopTick {
		s.tick(false)
		s.lastInputTick = time.Now()
	}
	for _, frame := range list {
		if err := s.frame(frame); err != nil {
			return err
		}
	}

	// Consume stops and movement before resolving a due swing. A busy
	// connection might never reach the read-timeout branch above.
	if len(list) > 0 && s.autoAttack && !time.Now().Before(s.nextBasicAttackAt) {
		s.tickAutoAttack()
	}

	return nil
}

// publishItems gives other sessions the current bags when a pickup, a used item
// or any other change did not publish them itself.
func (s *Session) publishItems() {
	if p := s.player; p != nil && s.char != nil {
		p.publishItems(s.items)
	}
}

// close persists the active character and releases the account.
func (s *Session) close() {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	s.leaveWorld(true)
	if s.accountID != 0 {
		if err := db.TryGameLogout(int32(s.accountID), s.sessionID); err != nil {
			s.log.Printf("GX Server World logout procedure failed: %v", err)
		}
		releaseAccount(s.accountID, s.sessionID)
	}
}

// leaveWorld saves and unregisters the active character.
func (s *Session) leaveWorld(disconnect bool) bool {
	if s.char == nil {
		return true
	}
	if s.player != nil {
		s.endMyShop()
		s.closeMyShopView()
		s.drainRewards(s.player)
		s.tickPvP()
		s.duelForfeit()
		s.applyDuelWins()
	}
	s.reviveOnExit(s.exitDeathLoss())
	if err := db.SaveCharacterExit(*s.char, s.buffSnapshot(), s.skillDelaySnapshot(), s.questSnapshot()); err != nil {
		s.logErr("save character exit", err)
		if !disconnect {
			return false
		}
	}
	s.useNpc(0)
	s.endGMGuildRanking(true)
	s.guildDisconnect()
	if s.player != nil {
		s.player.Unregister()
		s.player = nil
	}
	s.char, s.look = nil, equipmentLook{}
	return true
}

// send writes a frame to this client: AES-CTR until the initial character
// state, the stateless expanded XOR afterwards.
func (s *Session) send(frame []byte, label string) {
	if s.persistenceFailed {
		return
	}
	if s.operation != nil {
		s.operation.packet(frame, label, false)
		return
	}
	if s.aesSend == nil || len(frame) <= 2 {
		return
	}
	var body []byte
	if s.expanded {
		body = crypto.ExpandedXOR(frame[2:])
	} else {
		body = s.aesSend.Transform(frame[2:])
	}
	if err := s.out.write(append(append([]byte{}, frame[:2]...), body...)); err != nil {
		s.log.Printf("GX Server World failed to send %s: %v", label, err)
	}
}

func (s *Session) equipment() EquipmentStats {
	e := GetEquipmentStats(s.items)
	s.syncElements(e)
	applyPassives(&e, s.skills)
	e = addBuffs(e, s.buffs)
	applyKCStatus(&e, s.faction)
	e.AttackAttr, e.DefenseAttr = s.elements.attack, s.elements.defense
	for _, b := range s.buffs {
		if !b.MapCurse {
			continue
		}
		switch {
		case b.Effect == typeEffectBuff && b.Detail == 94 && b.Attr < 9:
			e.AttackAttr = b.Attr
		case b.Effect == typeEffectBuff && b.Detail == 95:
			e.DefenseAttr = b.Attr
		case b.Effect == typeEffectDebuff && b.Detail == 68:
			e.DefenseAttr = 0
		}
	}
	if s.player != nil {
		s.player.UpdateElements(e.AttackAttr, e.DefenseAttr)
	}
	return e
}
func (s *Session) stats() CharacterStats {
	st := StatsFor(s.char, s.equipment())
	if form := s.activeForm(); form.kind == proto.FormEvolution {
		if mob := db.MustDefs().Mobs[form.mob]; mob != nil {
			st.Attack[attackMelee] = boundedCombatStat(int64(st.Attack[attackMelee]) + int64(mob.Attack))
			st.Attack[attackRanged] = boundedCombatStat(int64(st.Attack[attackRanged]) + int64(mob.Attack))
			st.Guard[attackMelee] = boundedCombatStat(int64(st.Guard[attackMelee]) + int64(mob.Defense))
			st.Guard[attackRanged] = boundedCombatStat(int64(st.Guard[attackRanged]) + int64(mob.Defense))
			st.Guard[attackMagic] = boundedCombatStat(int64(st.Guard[attackMagic]) + int64(mob.Magic))
			kind := attackMelee
			if st.RangedWeapon {
				kind = attackRanged
			}
			st.MinAttack = uint32(st.Attack[kind])
			st.MaxAttack = satAdd(st.MinAttack, st.Variance)
			st.Defense, st.Resistance = uint32(st.Guard[attackMelee]), uint32(st.Guard[attackMagic])
		}
	}
	if s.char != nil {
		s.char.CurrentHP, s.char.CurrentMP, s.char.CurrentSP = st.CurrentHP, st.CurrentMP, st.CurrentSP
	}
	return st
}

func (s *Session) sendStatPackets() {
	if s.char == nil {
		return
	}
	s.syncPlayerSpeed(false)
	st := s.stats()
	for _, p := range statPackets(s.char, &st) {
		s.send(p.Packet, p.Label)
	}
}

// drainRewards applies bounded, coalesced rewards before normal simulation or
// logout. Aggregation keeps individual scaling/rounding and caps unchanged.
func (s *Session) drainRewards(p *ConnectedPlayer) {
	s.applyLoot(p)
	for mob, count := range p.pendingQuestKills() {
		if s.questKillCount(mob, count) {
			p.ackQuestKills(mob, count)
		}
	}
	snapshot := p.peekRewardTotals()
	bonus, gold := s.experienceBonus(), snapshot.gold
	trailingExperience := snapshot.experience.scaled(bonus)
	if len(snapshot.perfect) == 0 && trailingExperience == 0 && gold == 0 {
		return
	}
	before := *s.char
	after := before
	var credited experienceCredit
	for _, event := range snapshot.perfect {
		_, ordinary := applyExpGain(&after, event.before.scaled(bonus))
		award := applyExperienceAward(&after, experienceScaled(event.amount, bonus), true)
		credited.base += ordinary + award.base
		credited.perfect += award.perfect
	}
	_, ordinary := applyExpGain(&after, trailingExperience)
	credited.base += ordinary
	levels := after.Level - before.Level
	if credited.base == 0 && credited.perfect == 0 && gold == 0 {
		p.ackRewardTotals(snapshot)
		return
	}
	if levels > 0 {
		full := StatsFor(&after, s.equipment())
		after.CurrentHP, after.CurrentMP, after.CurrentSP = full.MaxHP, full.MaxMP, full.MaxSP
	}
	after.Money = uint32(min(uint64(after.Money)+uint64(gold), db.MoneyCap))
	change := db.CharacterChange{Before: before, After: after, ItemsBefore: s.items, ItemsAfter: s.items}
	if err := db.CommitGameplay([]db.CharacterChange{change}, nil); err != nil {
		s.logErr("reward transaction", err)
		return
	}
	*s.char = after
	p.ackRewardTotals(snapshot)
	s.syncPlayer()
	s.partyPools()
	s.notifyExpGain(credited, levels)
	if gold > 0 {
		s.send(buildSetMoney(s.char.Money), "0x0213 party gold share")
	}
}

// normalize derives the base pools from StatusDefs (Chars only stores the
// current HP/MP/SP). Effective clamping waits for equipment and buffs.
func normalize(ch *db.Character) {
	ch.MaxHP, ch.MaxMP, ch.MaxSP = basePools(ch)
	// Equipped/buff maxima are not available yet; clamp after they are loaded.
}

// tick runs the per-iteration work: mailboxes, buffs, regen, casts and
// the auto-attack swing.
func (s *Session) tick(idle bool) {
	if s.char == nil {
		return
	}
	if s.auctionContact && !s.auctionNPC(s.usingNpc) {
		s.useNpc(0)
	}
	if p := s.player; p != nil {
		if t := p.TakeTeleport(); t != nil {
			s.applyTeleport(t.MapID, t.X, t.Y, t.Z, "queued teleport")
		}
		if trade := p.takeTradeCommit(); trade != nil {
			if other := FindPlayerByID(trade.partner(p.CharacterID)); other != nil {
				s.finalizeTrade(trade, other)
			}
		}

		s.drainRewards(p)
		for _, d := range p.TakeDamage() {
			if s.dead {
				break
			}
			if s.applyIncomingMobDamage(d) {
				s.dead, s.autoAttack, s.cast = true, false, nil
				s.lastActionAt, s.nextBasicAttackAt = time.Time{}, time.Time{}
				s.dash = nil
				s.pendingSkill = nil
				s.lastSkillID = 0
				s.clearBuffsOnDeath()
			}
		}
	}
	s.processBuffs()
	s.tickPotentials(time.Now())
	s.tickFireThorn(time.Now())
	s.tickDetection(time.Now())
	s.tickTransform()
	s.tickTraps(time.Now())
	s.tickReveal()
	s.tickSkillOnce()
	s.tickFriendly()
	s.tickSocial()
	s.tickUserHits()
	s.tickPvP()
	s.tickDuel()
	s.tickMyShop()
	if s.player != nil && s.player.kcRefresh.Swap(false) {
		s.sendStatPackets() // ApplyKillCountAllUser -> UpdateKCStatus
	}
	s.tickGuildDuel()
	s.applyDuelWins()
	s.tickReturnToTown()
	s.tickTeleportStone(time.Now())
	s.tickTeleportRune(time.Now())
	s.tickPartySummon(time.Now())
	s.tickSummonOffer(time.Now())
	s.tickMovementRune(time.Now())
	s.tickForcedTeleport()
	s.completePendingGuild()
	s.tickRebirth(time.Now())
	if s.char == nil {
		return
	}
	s.updateWeather(time.Now(), false)
	s.syncPlayerSpeed(false)
	s.tickEquipmentLook(time.Now())
	s.publishPlayerEffects()
	s.publishVitals()
	s.tickTargetEffects(time.Now())
	s.tickTargetHealth()
	s.tickLoading(time.Now())
	s.tickVehicle(time.Now())
	now := time.Now()
	s.tickPlayerMovement(now)
	s.recoveryTick()
	s.tickAutoCure(now)
	s.syncQuestNPCCatalog(false)
	s.syncQuestMobCatalog(false)
	if time.Since(s.lastQuestCheck) >= 5*time.Second {
		s.lastQuestCheck = time.Now()
		s.questTimers()
	}
	s.processPendingSkill()
	s.processPendingCast()
	if idle {
		s.tickAutoAttack()
	}
	s.tickIdleVariation(now)
	// Resolve incoming attacks and periodic damage before committing a logout.
	if !s.logoutAt.IsZero() && !time.Now().Before(s.logoutAt) {
		s.handleLogout()
	}
}

// recoveryTick is CUser::UpdateRecover every 5 seconds: the mode seen at
// the previous tick decides the amount (0 sitting: 5% of each maximum plus
// the sitting abilities' percent plus the flat sitting recovery; 1
// standing: the flat standing recovery; 2 in combat: the flat in-combat
// recovery), then the mode for the next tick is taken (in combat, else
// sitting or standing). Viewers get 0x0505 (absolute pools) and the character
// 0x0521.
func (s *Session) recoveryTick() {
	if time.Since(s.lastRegenAt) < recoveryInterval {
		return
	}
	s.lastRegenAt = time.Now()
	mode := s.regenMode
	switch {
	case s.inCombat():
		s.regenMode = 2
	case s.player != nil && s.player.IsSitting():
		s.regenMode = 0
	default:
		s.regenMode = 1
	}
	if s.dead {
		return
	}
	st := s.stats()
	if st.CurrentHP == 0 {
		return
	}
	hp, sp, mp := recoveryPulse(&st, mode)
	hp, mp, sp = s.healDelta(hp, mp, sp)
	if hp+mp+sp == 0 {
		return
	}
	s.persist()
	after := s.stats()
	sendNear(s.char.MapID, s.char.PosX, s.char.PosZ, BroadcastRadius,
		buildCharacterReviveHitpoints(s.char.ID, after.CurrentHP, after.CurrentMP, after.CurrentSP), "0x0505 recover pools")
	s.send(buildCurrentHitpoints(&after), "0x0521 recover set")
}

// inCombat approximates the original attack mode: swinging, or a hit
// given or taken within the last recovery interval.
func (s *Session) inCombat() bool {
	return s.autoAttack || time.Since(s.lastCombatAt) < recoveryInterval
}

// deadGated lists the inputs ignored while dead (revive is 0x0553).
func deadGated(op packet.Opcode) bool {
	switch op {
	case packet.CharacterMove, packet.CharacterMobAutoAttack, packet.CharacterUserAutoAttack, packet.SkillUse, packet.SkillUseNoTarget,
		packet.UseItem, packet.ChangeAppearance, packet.UseVehicle:
		return true
	}
	return false
}

func (s *Session) frame(f []byte) error {
	if s.aesRecv == nil {
		op, _ := packet.U16(f[2:4])
		if packet.Opcode(op) == packet.GameHandshake && len(f) >= 24 {
			return s.handshake(f)
		}
		return fmt.Errorf("world handshake required")
	}
	p := s.aesRecv.Transform(f[2:])
	if len(p) < 2 {
		return nil
	}
	o, _ := packet.U16(p)
	op := packet.BaseOpcode(o)
	if op != packet.CharacterMove {
		s.log.Debugf("GX Server World opcode=0x%04X", o)
	}
	if s.dead && deadGated(op) {
		return nil
	}
	err := s.dispatch(op, p)
	s.duelSyncWager()
	return err
}

func (s *Session) handshake(f []byte) error {
	uid, _ := packet.U32(f[4:8])
	var identity [16]byte
	copy(identity[:], f[8:24])
	h, err := session.Consume(uid, identity)
	if err != nil {
		s.log.Printf("GX Server World rejected handshake for user_uid=%d: %v", uid, err)
		return fmt.Errorf("invalid world login handoff")
	}
	if !acquireAccount(uid, h.SessionID) {
		s.log.Printf("GX Server World rejected user_uid=%d: already connected", uid)
		return fmt.Errorf("account already connected")
	}
	s.accountID, s.sessionID = uid, h.SessionID
	s.credentialVersion = h.CredentialVersion
	s.authorizationAt = time.Now().Add(30 * time.Second)
	if a, err := db.AccountByUID(int32(uid)); err == nil {
		if !db.CanPlay(int32(a.Status)) || a.CredentialVersion != h.CredentialVersion {
			return fmt.Errorf("account authorization changed")
		}
		s.account = a
		s.faction, s.isAdmin = a.Country, a.Admin
		s.isTester = accountIsTester(a)
		// Game masters start in turbo; /turbo turns it off for the session.
		s.gmTurbo, s.gmAutoCure = a.Admin, false
		if !isValidFaction(s.faction) {
			s.faction = FactionNone
		}
		s.log.SetTag(s.log.Tag() + "/" + a.UserID)
	} else {
		return fmt.Errorf("world account unavailable: %w", err)
	}
	var key, loginIV [16]byte
	copy(key[:], h.AESMaterial[:16])
	copy(loginIV[:], h.AESMaterial[16:])
	iv := crypto.DeriveWorldAESIV(loginIV)
	s.aesRecv, s.aesSend = crypto.NewAESCTR(key, iv), crypto.NewAESCTR(key, iv)
	s.log.Printf("GX Server World session ready user_uid=%d faction=%d admin=%t", uid, s.faction, s.isAdmin)
	s.send(buildWorldHandshake(), "0xA301 handshake ok")
	s.sendCharacterSelect()
	return nil
}

func (s *Session) sendCharacterSelect() {
	s.sendRoster()
	s.send(buildAccountFaction(s.faction), "0x0109 account faction")
}

func (s *Session) refreshCharacters() {
	chars, err := db.CharactersForAccount(s.accountID)
	if err != nil {
		s.log.Printf("GX Server World failed to list characters: %v", err)
		return
	}
	s.characters = chars
}

// noLiveCharacter allows either faction to be picked again.
func (s *Session) noLiveCharacter() bool {
	return !slices.ContainsFunc(s.characters, func(c db.Character) bool { return !c.PendingDelete })
}

func (s *Session) sendRoster() {
	s.refreshCharacters()
	chars := s.characters
	if s.faction != FactionNone {
		var enchants proto.SelectEnchants
		var frames [][][]byte // each slot frame, then its cosmetic equipment frames
		for slot := uint8(0); slot < characterListSize; slot++ {
			frame := buildEmptyCharacterListSlot(slot)
			var cosmetics [][]byte
			for i := range chars {
				if chars[i].Slot == slot {
					normalize(&chars[i])
					items, _ := db.CharacterItems(chars[i].ID)
					frame = buildCharacterListSlot(&chars[i], items)
					for _, equipped := range [...]uint8{proto.PetSlot, proto.CostumeSlot, proto.WingSlot, proto.AuraSlot} {
						if equippedItem(items, equipped) != nil {
							cosmetics = append(cosmetics, buildCharacterEquipment(&chars[i], items, equipped))
						}
					}
					for hand, equip := range [2]uint8{5, 6} {
						if it := equippedItem(items, equip); it != nil && int(slot) < len(enchants) {
							enchants[slot][hand] = enchantLevel(it)
						}
					}
				}
			}
			frames = append(frames, append([][]byte{frame}, cosmetics...))
		}
		// Ahead of the slots, so the levels are there when a character appears.
		s.send(selectEnchantsFrame(enchants), "0x7F34 selection enchants")
		for _, group := range frames {
			s.send(group[0], "0x0101 character slot")
			for _, cosmetic := range group[1:] {
				s.send(cosmetic, "0x0507 character slot cosmetic")
			}
		}
	}
}

// selectEnchantsFrame puts the packet's body in a length-prefixed frame.
func selectEnchantsFrame(v proto.SelectEnchants) []byte {
	w := packet.New(packet.Opcode(proto.GXSelectEnchants))
	for _, hands := range v {
		w.U8(hands[0])
		w.U8(hands[1])
	}
	return w.MustFinish()
}

func (s *Session) logErr(what string, err error) {
	if err != nil {
		s.log.Errorf("GX Server World %s failed: %v", what, err)
		storageFailure(err)
	}
}

func (s *Session) handleCreateCharacter(p []byte) {
	if len(p) < 10 {
		return
	}
	nc := db.NewCharacter{Slot: p[2], Race: p[3], Hair: p[5], Face: p[6], Height: p[7], Class: p[8],
		Gender: p[9], Name: packet.FixedText(p[10:])}
	s.createCharacter(nc)
}

func (s *Session) createCharacter(nc db.NewCharacter) {
	reject := func(why string) {
		s.log.Printf("GX Server World rejected create character name=%q slot=%d: %s", nc.Name, nc.Slot, why)
		s.send(buildCreateCharacterResult(false), "0x0102 create character rejected")
	}
	if nc.Slot >= MaxCharacterSlots {
		reject("slot out of range")
		return
	}
	// CUser::PacketCharacter: spaces are dropped and at least two
	// characters must remain; the family/job pair and mode must be valid.
	nc.Name = strings.ReplaceAll(nc.Name, " ", "")
	if proto.NameLength(nc.Name) < 2 || len(nc.Name) > 18 {
		reject("name length")
		return
	}
	if !proto.CharacterNameLetters(nc.Name) {
		reject("name has characters other than digits and letters of one language")
		return
	}
	if !(db.ClassKey{Race: nc.Race, Job: nc.Class}).Playable() {
		reject("invalid race, class or mode")
		return
	}
	if _, used, err := db.CharacterIDInSlot(s.accountID, nc.Slot); err != nil || used {
		reject("slot occupied")
		return
	}
	if taken, err := db.NameTaken(nc.Name); err != nil || taken {
		reject("name in use")
		return
	}
	// Map.ini start position per race; CUser::ProcessCharacterCreate stats
	// and pools.
	start := mapConfig.Start[nc.Race]
	nc.MapID, nc.PosX, nc.PosY, nc.PosZ = start.MapID, start.X, start.Y, start.Z
	nc.Str, nc.Dex, nc.Rec, nc.Int, nc.Wis, nc.Luc = startingStats(nc.Race, nc.Class)
	nc.HP, nc.MP, nc.SP = newCharacterPools(nc.Race, nc.Class, nc.Rec, nc.Dex, nc.Wis)
	id, err := db.CreateCharacterWithItems(s.account, nc, starterItems(nc.Race, nc.Class))
	if err != nil {
		s.log.Printf("GX Server World create character failed: %v", err)
		reject("database")
		return
	}

	s.log.Printf("GX Server World created character id=%d name=%q map=%d", id, nc.Name, nc.MapID)
	s.send(buildCreateCharacterResult(true), "0x0102 create character ok")
	s.sendCharacterSelect()
}

func (s *Session) handleRename(p []byte) {
	if len(p) < 6 {
		return
	}
	id, _ := packet.U32(p[2:])
	name := packet.FixedText(p[6:])
	result := uint8(renameRejected)
	for i := range s.characters {
		c := &s.characters[i]
		if c.ID != id || !c.RenamePending || !validRename(name) {
			continue
		}
		taken, err := db.NameTaken(name)
		s.logErr("rename name check", err)
		if err != nil {
			break
		}
		if taken {
			result = renameNameUsed
			break
		}
		ok, err := db.RenameCharacter(s.accountID, id, c.Name, name)
		s.logErr("rename character", err)
		if ok {
			c.Name, c.RenamePending, result = name, false, renameOK
		}
	}
	s.log.Printf("GX Server World rename character id=%d name=%q result=%d", id, name, result)
	s.send(buildRenameResult(result), "0x010E rename character")
}

// validRename keeps the client minimum of three characters (0x46b520) and
// applies the creation letter rule. The column holds up to 18 bytes.
func validRename(name string) bool {
	return proto.NameLength(name) >= 3 && len(name) <= 18 && proto.CharacterNameLetters(name)
}

func (s *Session) selectCharacter(id uint32) {
	if s.char != nil {
		return
	}
	failed := func(what string, err error) {
		s.logErr(what, err)
		s.char, s.look = nil, equipmentLook{}
		s.send(buildCharResult(packet.SelectCharacter, false, id), "character data unavailable")
	}
	s.teleportStone = db.Item{}
	s.teleportCast = nil
	s.teleportRune = nil
	s.summonCastEnd = time.Time{}
	ch, err := db.CharacterDetail(s.accountID, id)
	if err != nil {
		s.log.Printf("GX Server World select character id=%d failed: %v", id, err)
		s.send(buildCharResult(packet.SelectCharacter, false, id), "0x0104 select character failed")
		return
	}
	normalize(&ch)
	originalMap := ch.MapID
	relocatedHeight := !validPlayerHeight(ch.PosY)
	// Instanced maps are not kept across sessions. Out-of-range saves
	// take precedence over the instance's usual bind point.
	if relocatedHeight || !s.canEnterMap(ch.MapID, ch.Level) {
		p := birthPosition(&ch)
		ch.MapID, ch.PosX, ch.PosY, ch.PosZ = p.MapID, p.X, p.Y, p.Z
	} else if mapCreateType(ch.MapID) != "" {
		ch.MapID, ch.PosX, ch.PosY, ch.PosZ = s.respawnDestination(&ch)
	}
	s.char = &ch
	s.log.SetTag(strings.SplitN(s.log.Tag(), "/", 3)[0] + "/" + s.account.UserID + "/" + ch.Name)
	s.items, err = db.CharacterItems(id)
	if err != nil {
		failed("load items", err)
		return
	}
	s.skills, err = db.CharacterSkills(id)
	if err != nil {
		failed("load skills", err)
		return
	}
	s.effectWatchID = 0
	s.lastActionAt, s.nextBasicAttackAt = time.Time{}, time.Time{}
	s.dash = nil
	s.pendingSkill = nil
	s.lastSkillID = 0
	s.skillCooldowns, s.itemCooldowns = map[uint16]time.Time{}, map[uint8]time.Time{}
	for i := range s.skills {
		k := &s.skills[i]
		if d := db.MustDefs().Skill(k.SkillID, k.Level); d != nil && skilltiming.ReuseSeconds(d.ResetTimeSeconds) == 0 {
			k.Delay = 0
		}
		if k.Delay > 0 {
			s.skillCooldowns[k.SkillID] = time.Now().Add(time.Duration(k.Delay) * time.Second)
		}
	}
	retainedCooldowns, err := db.ResetSkillCooldowns(id)
	if err != nil {
		failed("load retained skill cooldowns", err)
		return
	}
	for skillID, deadline := range retainedCooldowns {
		if deadline.After(s.skillCooldowns[skillID]) {
			s.skillCooldowns[skillID] = deadline
		}
	}
	for i := range s.skills {
		s.skills[i].Delay = s.remainingSkillDelay(s.skills[i].SkillID)
	}
	s.speedKnown = false
	s.movement = playerMovement{}
	s.elements = elementRuntime{}
	// GMs start transparent and unattackable (the original admin switches).
	s.gmConcealed, s.gmImmune = s.isAdmin, s.isAdmin
	s.gmAutoCure = false
	s.buffs, err = restoreBuffs(id, s.log)
	if err != nil {
		failed("load buffs", err)
		return
	}
	// Not published yet: the entry snapshot carries what remains.
	s.buffs = slices.DeleteFunc(s.buffs, func(b ActiveBuff) bool {
		return buffAboveMap(db.MustDefs().Skill(b.SkillID, b.SkillLevel), ch.MapID, s.isAdmin)
	})

	s.quickSlots, err = db.QuickSlots(id)
	if err != nil {
		failed("load quick slots", err)
		return
	}
	count := len(s.quickSlots)
	s.quickSlots = s.discardEmptyItemShortcuts(s.quickSlots)
	if len(s.quickSlots) != count {
		if err := db.SaveQuickSlots(id, s.quickSlots); err != nil {
			failed("remove empty item shortcuts", err)
			return
		}
	}
	s.stored, err = db.StoredItems(s.accountID)
	if err != nil {
		failed("load warehouse", err)
		return
	}
	s.points, err = db.Points(s.accountID)
	if err != nil {
		failed("load points", err)
		return
	}
	if err := s.loadQuests(); err != nil {
		failed("load quests", err)
		return
	}
	s.mounted, s.dead, s.cast, s.autoAttack = false, false, nil, false
	s.reviveOnExit(s.deathExpLoss()) // an older save left at 0 HP
	s.statusItemProtection = 0
	s.lastRegenAt, s.regenMode = time.Now(), 1 // InitEquipment
	s.refreshMapCurses(false)
	st := s.stats()
	s.log.Printf("GX Server World selected character id=%d items=%d skills=%d buffs=%d hp=%d/%d", id, len(s.items), len(s.skills), len(s.buffs), st.CurrentHP, st.MaxHP)
	if err := s.initPlayerMovement(time.Now()); err != nil {
		s.log.Printf("GX Server collision initialization failed: %v", err)
		s.char, s.look = nil, equipmentLook{}
		s.send(buildCharResult(packet.SelectCharacter, false, id), "collision resources unavailable")
		return
	}
	if originalMap != ch.MapID || relocatedHeight {
		if err := db.SaveCharacter(&ch); err != nil {
			failed("relocate character", err)
			return
		}
	}
	s.awaitingMapLoad = true
	s.send(buildCharResult(packet.SelectCharacter, true, id), "0x0104 select character ok")

	s.sendInitialState(&st)
	s.sendGiftBox()
}

// sendInitialState is the captured character-select sequence; afterwards
// the server->client direction switches to the expanded XOR scheme.
func (s *Session) sendInitialState(st *CharacterStats) {
	s.sendEnchantRules()
	s.sendOJLimits()
	s.sendChestCloakFits()
	s.socialFriends = nil
	s.socialReloadAt = time.Time{}
	s.socialRefresh.Store(false)
	s.sendSocial()
	ch := s.char
	for _, p := range []labeled{
		{buildWorldDay(), "0x0404 world day"},
		{buildCharacterDetails(ch, st), "0x0105 character details"},
		{buildKillCountUpdate(0, ch.Kills), "0x020E kills"},
		{buildKillCountUpdate(1, ch.Deaths), "0x020E deaths"},
		{buildKillCountUpdate(2, ch.Victories), "0x020E victories"},
		{buildKillCountUpdate(3, ch.Defeats), "0x020E defeats"},
		{buildKCStatus(s.faction), "0x0211 country kill count"},
		{buildAdditionalStats(st), "0x0526 additional stats"},
		{buildMaxHPMPSP(ch, st), "0x051F max hp/mp/sp"},
		{buildMaxEnergy(ch, 0, st.MaxHP), "0x050B max hp"},
		{buildMaxEnergy(ch, 1, st.MaxSP), "0x050B max sp"},
		{buildMaxEnergy(ch, 2, st.MaxMP), "0x050B max mp"},
		{buildCurrentHitpoints(st), "0x0521 current hp/mp/sp"},
		{buildSetMoney(ch.Money), "0x0213 set money"},
	} {
		s.send(p.Packet, p.Label)
	}
	for _, p := range buildInventoryPackets(s.items) {
		s.send(p, "0x0106 inventory")
	}
	for _, p := range []labeled{
		{buildCharacterSkills(s.skills), "0x0108 skills"},
	} {
		s.send(p.Packet, p.Label)
	}
	for _, p := range s.questListPackets() {
		s.send(p, "0x0901/0x0906 quests")
	}
	for _, p := range []labeled{
		{buildCharacterActiveBuffs(s.buffs), "0x010A active buffs"},
		{buildZeroCount(packet.BankItemList), "0xB101 bank"},
		{buildWarehouseItemList(s.stored), "0x0711 warehouse"},
		{buildZeroCount(packet.TeleportSavePositionList), "0x0225 saved teleports"},
		{buildAccountPoints(s.points), "0x2601 account points"},
		{buildCharacterSkillBar(s.quickSlots), "0x010B skill bar"},
	} {
		s.send(p.Packet, p.Label)
	}
	s.expanded = true
}

// handleMapLoaded (0x0201 from the client): send the map state, register
// the player and exchange visibility with nearby players.
func (s *Session) handleMapLoaded() {
	if !s.awaitingMapLoad {
		return
	}
	s.awaitingMapLoad, s.arrivalUntil = false, time.Time{}
	ch := s.char
	if ch == nil {
		return
	}
	s.send(buildCharacterMapPosition(ch), "0x020B set map position")
	s.send(buildCharacterEnteredMap(ch, s.isAdmin, true), "0x0201 entered map")
	s.gmReply("")
	s.sendPhysicsClock()
	s.send(buildCharacterShape(ch, s.faction, s.items, 0), "0x0303 character shape")
	s.send(buildCharacterMove(ch, 0, 0), "0x0501 character move")
	if s.player == nil {
		// Register and send the entry snapshot before live blessing broadcasts
		// can reach this character. This also closes the map-load interval.
		kcSendMu.Lock()
		s.player = RegisterPlayer(*ch, s.items, s.isAdmin, s.faction, s.out, s.logger, s)
		if snapshot := buildBlessingSnapshot(s.faction); snapshot != nil {
			s.send(snapshot, "GX blessing snapshot")
		}
		kcSendMu.Unlock()
		s.guildConnect()
	} else {
		s.clearView(false)
		s.player.SetMap(ch.MapID)
		s.player.UpdateCharacter(*ch)
		s.player.UpdateItems(s.items)
	}
	s.player.loading.Store(!s.loadingUntil.IsZero())
	s.equipment()
	s.syncPlayerSpeed(true)
	s.syncVisibility()
	s.send(s.player.visibilityPacket(), "GX visibility")
	s.sendGMModes()
	s.sendTesterRole()
	s.send(buildVehicleState(s.player.vehicleState()), "GX own vehicle state")
	s.sendRelicList()
	s.updateWeather(time.Now(), true)
	// CZone::EnterUser + SendCellInfoView: the 5x5 cells around the user.
	s.placeView()
	if s.gmMapLanding.at.ID == 0 {
		s.sendPlayerFeedback(proto.PlayerSpawnFeedback)
	}
	// The client seals its initial player cohort at the end of this catalog.
	s.syncQuestNPCCatalog(true)
	s.syncQuestMobCatalog(true)
	near := EntitiesInView(ch.MapID, cellFor(ch.PosX, ch.PosZ))
	others := s.player.knownIDs(viewUser)
	s.log.Printf("GX Server World map loaded map=%d npcs=%d mobs=%d players=%d", ch.MapID, len(near.NPCs), len(near.Mobs), len(others))
}

// handleMotion (0x0506): sit/stand persist; other motions are one-shot.
// The sender gets its own echo, which the client needs to play it.
func (s *Session) handleMotion(p []byte) {
	if len(p) < 3 || s.char == nil || s.compelled() {
		return
	}
	motion := p[2]
	if proto.IsIdleVariation(motion) {
		return // idle variations are selected by World
	}
	s.movement.idleSince = time.Time{}
	if motion == 2 && s.player != nil && s.player.vehicleState().State == proto.VehiclePassenger {
		s.dismount()
		return
	}
	if s.ridingVehicle() && motion != proto.MotionJump {
		return
	}
	s.cancelVehicleCast()
	if motion == proto.MotionJump {
		// A swing or cast has just been committed: no jump for that instant.
		if time.Now().Before(s.attackMoveUntil) {
			return
		}
		if !s.startMovementJump(time.Now()) {
			return
		}
		s.breakMassAmbush()
		s.autoAttack, s.pendingSkill = false, nil
		if s.cast != nil {
			s.cast = nil
			s.syncPlayerSpeed(false)
		}
	}
	if s.player != nil {
		switch motion {
		case MotionSitDown:
			s.player.SetSitting(true)
		case MotionStandUp:
			s.player.SetSitting(false)
		}
		if motion != MotionSitDown {
			s.endMyShop() // standing, jumping or any other motion ends the market
		}
	}
	s.broadcastNear(buildCharacterMotion(s.char.ID, motion), "0x0506 character motion", true)
}

// handleLogout (0x0107) returns to character select on the same
// connection; the account stays held.
// logoutDelay is the wait between 0x0107 from a seated character and the
// return to the character screen. The native client counts 10 s
// (0x4fcd70); GX uses 5 s. Combat and other interruptions can cancel it.
const logoutDelay = 5 * time.Second

func (s *Session) requestLogout() {
	if s.char == nil {
		s.handleLogout()
		return
	}
	if s.logoutAt.IsZero() {
		s.logoutAt = time.Now().Add(logoutDelay)
	}
}

// standUp ends the sitting posture when the character acts or takes damage.
// The echo tells the client and everyone nearby; a pending logout and an open
// market end with it.
func (s *Session) standUp() {
	s.interruptLogout()
	if s.char == nil || s.player == nil || !s.player.IsSitting() {
		return
	}
	s.player.SetSitting(false)
	s.endMyShop()
	s.broadcastNear(buildCharacterMotion(s.char.ID, MotionStandUp), "0x0506 stand up", true)
}

// interruptLogout uses the native stand-up echo to dismiss the client's
// countdown, including when the same attack subsequently kills the character.
func (s *Session) interruptLogout() {
	if s.logoutAt.IsZero() {
		return
	}
	s.logoutAt = time.Time{}
	if s.player != nil {
		s.player.SetSitting(false)
	}
	s.endMyShop()
	s.broadcastNear(buildCharacterMotion(s.char.ID, MotionStandUp), "0x0506 logout interrupted", true)
}

func (s *Session) handleLogout() {
	s.logoutAt = time.Time{}
	id := uint32(0)
	if s.char != nil {
		id = s.char.ID
	}
	if !s.leaveWorld(false) {
		if s.conn != nil {
			netx.Abort(s.conn)
		}
		return
	}
	s.awaitingMapLoad, s.loadingUntil, s.arrivalUntil = false, time.Time{}, time.Time{}
	s.gmMapLanding = gmMapLanding{}
	s.gmPortalBlocked = false
	s.buffs, s.cast, s.mounted, s.dead, s.autoAttack = nil, nil, false, false, false
	s.items, s.skills, s.quickSlots, s.stored, s.points = nil, nil, nil, nil, 0
	s.send(buildLeaveWorldAck(id), "0x0107 leave world ack")
	s.expanded = false
	s.weatherOverrideUntil = time.Time{}
	s.weatherCheck = time.Time{}
	s.sendCharacterSelect()
}
