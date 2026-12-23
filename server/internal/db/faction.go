package db

import (
	"database/sql"

	"github.com/Spelunkern/Shaiya-GX/server/internal/config"
)

// FactionNone is reported while the account has not chosen a faction yet.
const FactionNone = 2

// SaveCountry runs PS_GameData.dbo.usp_Save_Char_Country_E, inserting the
// UserMaxGrow row the first time an account picks a faction. A change of
// faction first makes pending deletions final (ps_dbAgent.exe
// CUser::ProcessDelReqNoTimeCheck), so they cannot be restored into it.
func SaveCountry(userUID int32, country uint8) error {
	pool, err := Pool(GameData)
	if err != nil {
		return err
	}
	c, cancel := ctx()
	defer cancel()
	return withTx(c, pool, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(c, `UPDATE PS_GameData_Chars SET DeleteDate=datetime('now','-1 day')
			WHERE ServerID=?1 AND UserUID=?2 AND Del=1 AND DeleteDate >= datetime('now','-2 hours')
			AND EXISTS (SELECT 1 FROM PS_GameData_UserMaxGrow WHERE ServerID=?1 AND UserUID=?2 AND Country<>?3)`,
			config.ServerID, userUID, int16(country)); err != nil {
			return err
		}
		_, err := tx.ExecContext(c, `INSERT INTO PS_GameData_UserMaxGrow(ServerID,UserUID,Country,MaxGrow) VALUES(?1,?2,?3,0) ON CONFLICT(ServerID,UserUID) DO UPDATE SET Country=excluded.Country`,
			config.ServerID, userUID, int16(country))
		return err
	})
}
