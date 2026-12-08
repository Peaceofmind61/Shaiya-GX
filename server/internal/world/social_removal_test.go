package world

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestFriendRemovalNotifiesOnlinePlayerOnlyWhenFriendshipExists(t *testing.T) {
	pool, err := db.Pool(db.GameData)
	if err != nil {
		t.Fatal(err)
	}
	const callerID, targetID = 1999999001, 1999999002
	_, err = pool.Exec(`INSERT INTO PS_GameData_FriendChars(CharID,FriendID,FriendName,Family,Grow,Job,Memo,Refuse,CreateDate) VALUES(?,?,'A',0,0,0,'',0,CURRENT_TIMESTAMP), (?,?,'B',0,0,0,'',0,CURRENT_TIMESTAMP)`, callerID, targetID, targetID, callerID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(`DELETE FROM PS_GameData_FriendChars WHERE CharID IN (?,?)`, callerID, targetID) })
	caller, _ := gmWireSession(t, db.Character{ID: callerID}, false)
	target, packets := gmWireSession(t, db.Character{ID: targetID}, false)
	player := RegisterPlayer(*target.char, nil, false, 0, target.out, target.logger, target)
	t.Cleanup(player.Unregister)
	caller.handleSocial(0x2205, proto.SocialIDPacket(proto.FriendDelete, targetID))
	p := waitWorldPacket(t, packets, proto.FriendDelete)
	if len(p) < 6 || binary.LittleEndian.Uint32(p[2:]) != callerID || !target.socialRefresh.Load() {
		t.Fatal("online friend was not properly notified")
	}
	var count int
	if err := pool.QueryRow(`SELECT COUNT(*) FROM PS_GameData_FriendChars WHERE (CharID=? AND FriendID=?) OR (CharID=? AND FriendID=?)`, callerID, targetID, targetID, callerID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("friend rows remaining: %d, %v", count, err)
	}
	_, err = pool.Exec(`INSERT INTO PS_GameData_FriendChars(CharID,FriendID,FriendName,Family,Grow,Job,Memo,Refuse,CreateDate) VALUES(?,?,'A',0,0,0,'',0,CURRENT_TIMESTAMP)`, targetID, callerID)
	if err != nil {
		t.Fatal(err)
	}
	target.socialRefresh.Store(false)
	caller.handleSocial(0x2205, proto.SocialIDPacket(proto.FriendDelete, targetID))
	select {
	case p := <-packets:
		t.Fatalf("unexpected notification: %x", p)
	case <-time.After(100 * time.Millisecond):
	}
	if target.socialRefresh.Load() {
		t.Fatal("unrelated social list marked for refresh")
	}
	if err := pool.QueryRow(`SELECT COUNT(*) FROM PS_GameData_FriendChars WHERE CharID=? AND FriendID=?`, targetID, callerID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("reverse row count: %d, %v", count, err)
	}
}
