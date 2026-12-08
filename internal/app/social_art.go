package app

import _ "embed"

// Player-created artwork keeps the memo control usable with older data packs.
//
//go:embed art/friend_memo.png
var socialMemoArtwork []byte
