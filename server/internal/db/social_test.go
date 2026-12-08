package db

import "testing"

func TestSQLiteSocialPersistenceAndIndependentLists(t *testing.T) {
	p := sqliteFixture(t)
	rows, err := p.Query(`SELECT CharName FROM PS_GameData_Chars WHERE Del=0 ORDER BY CharID LIMIT 2`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	rows.Close()
	if len(names) != 2 {
		t.Fatal("fixture needs two characters")
	}
	a, err := SocialCharacter(names[0])
	if err != nil {
		t.Fatal(err)
	}
	b, err := SocialCharacter(names[1])
	if err != nil {
		t.Fatal(err)
	}
	if err = AddFriends(a, b); err != nil {
		t.Fatal(err)
	}
	if err = AddSocial(a.ID, b, true); err != nil {
		t.Fatal(err)
	}
	memo := "Tank's note; SELECT 1"
	if err = SocialMemo(a.ID, b.ID, memo, false); err != nil {
		t.Fatal(err)
	}
	found := false
	friends, err := SocialContacts(a.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range friends {
		if v.ID == b.ID {
			found = v.Memo == memo
		}
	}
	if !found || !SocialBlocked(a.ID, b.ID) {
		t.Fatal("friend memo or independent block lost")
	}
	if err = RemoveSocial(a.ID, b.ID, false); err != nil {
		t.Fatal(err)
	}
	if !SocialBlocked(a.ID, b.ID) {
		t.Fatal("deleting friend removed block")
	}
	friends, err = SocialContacts(b.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	found = false
	for _, v := range friends {
		if v.ID == a.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("friend acceptance did not persist both directions")
	}
	if err = RemoveSocial(a.ID, b.ID, true); err != nil {
		t.Fatal(err)
	}
	if SocialBlocked(a.ID, b.ID) {
		t.Fatal("unblock did not persist")
	}
}

// Deleting a friend ends the friendship on both lists.
func TestRemoveFriendsClearsBothLists(t *testing.T) {
	p := sqliteFixture(t)
	rows, err := p.Query(`SELECT CharName FROM PS_GameData_Chars WHERE Del=0 ORDER BY CharID LIMIT 2`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	rows.Close()
	if len(names) != 2 {
		t.Fatal("fixture needs two characters")
	}
	a, err := SocialCharacter(names[0])
	if err != nil {
		t.Fatal(err)
	}
	b, err := SocialCharacter(names[1])
	if err != nil {
		t.Fatal(err)
	}
	if err = AddFriends(a, b); err != nil {
		t.Fatal(err)
	}
	if removed, err := RemoveFriends(a.ID, b.ID); err != nil || !removed {
		t.Fatalf("remove friends = %t, %v", removed, err)
	}
	for _, pair := range [][2]uint32{{a.ID, b.ID}, {b.ID, a.ID}} {
		friends, err := SocialContacts(pair[0], false)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range friends {
			if v.ID == pair[1] {
				t.Fatalf("character %d still lists %d as a friend", pair[0], pair[1])
			}
		}
	}
}

func TestRemoveFriendsRequiresCallersEntry(t *testing.T) {
	p := sqliteFixture(t)
	if _, err := p.Exec(`INSERT INTO PS_GameData_FriendChars(CharID,FriendID,FriendName,Family,Grow,Job,Memo,Refuse,CreateDate) VALUES(91002,91001,'A',0,0,0,'',0,CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	removed, err := RemoveFriends(91001, 91002)
	if err != nil || removed {
		t.Fatalf("missing caller entry = %t, %v", removed, err)
	}
	var count int
	if err := p.QueryRow(`SELECT COUNT(*) FROM PS_GameData_FriendChars WHERE CharID=91002 AND FriendID=91001`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("reverse entry count = %d, %v", count, err)
	}
}
