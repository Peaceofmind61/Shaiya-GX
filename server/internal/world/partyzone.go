package world

import (
	"sync"
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// Party dungeons (Map.ini CreateType P) and instance expiry follow
// ps_game.exe:
//
//   - CUser::PacketMaininterface 0x020A (portal) to a P map: closed outside
//     its CreateTime slots (CMap::IsPartyInsZoneOpenTime, all 7 entries;
//     none means always open) -> 0x020A (portal, 9); without a party -> 4;
//     the party's instance full (CWorld::FindPartyInsZone: users + waiting
//     >= EnterMaxUser) -> 11; fewer members than CreateMinUser -> 10.
//   - CWorld::GetZoneByMapID: one instance per party (owner = party id),
//     created on first entry.
//   - CWorldThread::Update: an instance with nobody in it gets an expiry of
//     ExpireTime minutes + 30 s the first time it is empty (not reset when
//     users come back) and is destroyed once empty past it.
//   - An empty party instance whose party (or raid) has been disbanded is
//     destroyed at once: nobody can enter it again.

const (
	portalClosed     = 9
	portalNoParty    = 4
	portalPartySmall = 10
	portalPartyFull  = 11
	portalLevel      = 13 // GX: the original ignores a level refusal silently
	// CUser::PacketMaininterface case 0x020A, guild maps (client SysMsg 8038...).
	portalGuildOnly   = 0 // 8038: needs a guild
	portalRankTime    = 1 // 8039: no ranking battle now
	portalRankLimit   = 3 // 8041: guild outside the top 30
	portalHouseNone   = 6 // 8044: no guild house bought
	portalHouseNew    = 7 // 8047: house opens five days after the purchase
	portalHouseFee    = 8 // 8045: upkeep not paid
	partyCreateType   = "P"
	houseCreateType   = "H"
	guildCreateType   = "G"
	instanceSweepTick = time.Second
)

// partyOpen is IsPartyInsZoneOpenTime.
func partyOpen(z ZoneConfig, now time.Time) bool {
	return len(z.Schedule) == 0 || grbOpen(z.Schedule, now)
}

// findInstance is the zone of mapID owned by owner.
func findInstance(mapID uint16, owner uint32) (uint16, bool) {
	realm.instanceMu.Lock()
	defer realm.instanceMu.Unlock()
	for zone, m := range realm.instanceMaps {
		if m == mapID && realm.instanceOwner[zone] == owner {
			return zone, true
		}
	}
	return 0, false
}

// partyID returns the user's party id and member count (0 without one).
func partyOfPlayer(p *ConnectedPlayer) (uint32, int) {
	partyMu.Lock()
	defer partyMu.Unlock()
	if pt := partyOf(p); pt != nil {
		return pt.id, len(pt.members)
	}
	return 0, 0
}

// destinationZone keeps local teleports in the current copy of a map.
func (s *Session) destinationZone(target uint16) uint16 {
	if target == realMap(s.char.MapID) {
		return s.char.MapID
	}
	return target
}

// portalGate is the 0x020A checks for an instanced target map; 0 lets the
// user through.
func (s *Session) portalGate(target uint16) uint8 {
	if s.char != nil && target == realMap(s.char.MapID) {
		return 0
	}
	z, ok := mapConfig.Zones[target]
	if !ok {
		return 0
	}
	switch z.CreateType {
	case grbCreateType:
		return s.rankPortalGate(z)
	case houseCreateType:
		return s.housePortalGate()
	case guildCreateType:
		return s.guildOnlyPortalGate()
	case partyCreateType:
	default:
		return 0
	}
	if !partyOpen(z, grbNow()) {
		return portalClosed
	}
	id, members := partyOfPlayer(s.player)
	if id == 0 {
		return portalNoParty
	}
	if zone, ok := findInstance(target, id); ok && zone != s.char.MapID && len(PlayersOnMap(zone)) >= z.EnterMaxUser {
		return portalPartyFull
	}
	if members < z.CreateMinUser {
		return portalPartySmall
	}
	return 0
}

func buildPortalResult(index, result uint8) []byte {
	w := packet.New(packet.CharacterEnteredPortal)
	w.U8(index)
	w.U8(result)
	return w.MustFinish()
}

// enterPartyInstance is GetZoneByMapID's party case.
func (s *Session) enterPartyInstance(mapID uint16) (uint16, bool) {
	id, _ := partyOfPlayer(s.player)
	if id == 0 {
		return 0, false
	}
	// Members arriving together must share one copy, so only one creates it.
	instanceExpiryMu.Lock()
	defer instanceExpiryMu.Unlock()
	if zone, ok := findInstance(mapID, id); ok {
		return zone, true
	}
	zone, err := createInstance(mapID, id)
	if err != nil {
		s.log.Printf("GX Server World party instance failed: %v", err)
		return 0, false
	}
	s.log.Printf("GX Server World party instance zone=%d map=%d party=%d", zone, mapID, id)
	return zone, true
}

var (
	instanceExpiryMu sync.Mutex
	instanceExpiry   = map[uint16]time.Time{}
)

// livePartyIDs lists the parties and raids that still have members online.
func livePartyIDs() map[uint32]bool {
	partyMu.Lock()
	defer partyMu.Unlock()
	realm.registryMu.RLock()
	defer realm.registryMu.RUnlock()
	ids := map[uint32]bool{}
	for _, players := range realm.registry {
		for _, p := range players {
			if pt := partyOf(p); pt != nil {
				ids[pt.id] = true
			}
		}
	}
	return ids
}

// TickInstances is CWorldThread::Update's instance expiry. The GRB owns
// its instances until the battle closes, even when the entire guild leaves.
func TickInstances(now time.Time, log logPrinter) {
	realm.instanceMu.Lock()
	zones := make(map[uint16]uint16, len(realm.instanceMaps))
	for z, m := range realm.instanceMaps {
		zones[z] = m
	}
	realm.instanceMu.Unlock()
	// Read after the zone list, so the party of every listed zone already
	// existed. Taken before instanceExpiryMu to keep partyMu outside it.
	parties := livePartyIDs()
	instanceExpiryMu.Lock()
	defer instanceExpiryMu.Unlock()
	for z := range instanceExpiry {
		if _, ok := zones[z]; !ok {
			delete(instanceExpiry, z)
		}
	}
	for zone, m := range zones {
		if mapConfig.Zones[m].CreateType == grbCreateType || len(PlayersOnMap(zone)) > 0 {
			continue
		}
		disbanded := mapConfig.Zones[m].CreateType == partyCreateType && !parties[instanceOwnerOf(zone)]
		at, set := instanceExpiry[zone]
		if !set && !disbanded {
			instanceExpiry[zone] = now.Add(mapConfig.Zones[m].Expire)
			continue
		}
		if disbanded || !now.Before(at) {
			delete(instanceExpiry, zone)
			destroyInstance(zone)
			log.Printf("GX Server World instance zone=%d map=%d expired", zone, m)
		}
	}
}

// guildOnlyPortalGate is CreateType G (map type 4): any guild member may enter.
func (s *Session) guildOnlyPortalGate() uint8 {
	if s.player == nil {
		return portalGuildOnly
	}
	guildMu.Lock()
	defer guildMu.Unlock()
	if s.player.guild.guild == nil {
		return portalGuildOnly
	}
	return 0
}

// housePortalGate is CreateType H (map type 6): a guild in the top 30 with a
// bought, paid and settled house. A GM-founded guild's house skips the ranking.
func (s *Session) housePortalGate() uint8 {
	if s.player == nil {
		return portalGuildOnly
	}
	guildMu.Lock()
	defer guildMu.Unlock()
	g := s.player.guild.guild
	switch {
	case g == nil:
		return portalGuildOnly
	case g.Rank > grbRankedGuilds && !g.gmHouse:
		return portalRankLimit
	case g.BuyHouse == 0:
		return portalHouseNone
	case g.UseHouse == 0:
		return portalHouseNew
	case g.UseHouse == 2:
		return portalHouseFee
	}
	return 0
}

// rankPortalGate is CreateType R (map type 5): a guild and an open battle. The
// original's one-entry-per-battle rule is left out. A GM who owns the guild may
// enter at any time.
func (s *Session) rankPortalGate(z ZoneConfig) uint8 {
	if s.player == nil || s.char == nil {
		return portalGuildOnly
	}
	guildMu.Lock()
	g := s.player.guild.guild
	gm := g != nil && s.isAdmin && g.Master == s.char.Name
	guildMu.Unlock()
	switch {
	case g == nil:
		return portalGuildOnly
	case gm:
		return 0
	}
	if !grbOpen(grbSlots(z), grbNow()) {
		return portalRankTime
	}
	return 0
}

// enterGuildHouse is GetZoneByMapID's house case: the guild's own instance,
// created on first entry.
func (s *Session) enterGuildHouse(mapID uint16) (uint16, bool) {
	if s.player == nil {
		return 0, false
	}
	guildMu.Lock()
	g := s.player.guild.guild
	var id uint32
	if g != nil {
		id = g.ID
	}
	guildMu.Unlock()
	if id == 0 {
		return 0, false
	}
	instanceExpiryMu.Lock()
	defer instanceExpiryMu.Unlock()
	zone, ok := findInstance(mapID, id)
	if !ok {
		var err error
		if zone, err = createInstance(mapID, id); err != nil {
			s.log.Printf("GX Server World guild house instance failed: %v", err)
			return 0, false
		}
	}
	delete(instanceExpiry, zone)
	return zone, true
}
