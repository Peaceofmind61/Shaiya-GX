package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const WarehouseWidth, WarehouseHeight, WarehousePageSize = 333, 380, 40

// Bank frame and tabs: ctor 0x45fad0, input 0x45fc50, draw 0x45ffc0.
type Warehouse struct {
	Position WindowPosition
	// RemotePosition is where the personal warehouse sits (keeper or
	// Warehouse Call); Remote selects it. It opens beside the inventory
	// instead of moving the inventory.
	RemotePosition WindowPosition
	Remote         bool
	TitleFont      *Font // the large title face; nil draws in the text font
	frame, bag     *render.Texture
	tabs           [2]*render.Texture
	close          Button
	hover, held    int
}

func NewWarehouse(t Textures) (*Warehouse, error) {
	ld := &loader{t: t}
	v := &Warehouse{frame: ld.get("bank.png"), bag: ld.get("inven_bag.png"), hover: -1, held: -1}
	v.tabs = [2]*render.Texture{ld.get("store_slot_button1.png"), ld.get("store_slot_button2.png")}
	v.close = nativeClose(ld.get("talk1_close_button.png"), 309, 5)
	return v, ld.err
}

func (v *Warehouse) Origin(w, h int) (int, int) {
	x, y := min(32, max(0, w-WarehouseWidth)), min(82, max(0, h-WarehouseHeight))
	if v == nil {
		return x, y
	}
	if v.Remote {
		return v.RemotePosition.Origin(w, h, WarehouseWidth, WarehouseHeight, x, y)
	}
	x, y = v.Position.Origin(w, h, WarehouseWidth, WarehouseHeight, x, y)
	return commerceOrigin(x, y, w, WarehouseWidth) // room for the bag docked on the left
}

// Pos is the position the window is dragged and saved with.
func (v *Warehouse) Pos() *WindowPosition {
	if v.Remote {
		return &v.RemotePosition
	}
	return &v.Position
}

func WarehouseCell(page int, slot uint8) (int, int, bool) {
	i := int(slot) - page*WarehousePageSize
	if page < 0 || page >= 6 || i < 0 || i >= WarehousePageSize {
		return 0, 0, false
	}
	return 15 + i%8*39, 146 + i/8*39, true
}
func WarehouseHit(x, y, page int) (uint8, bool) {
	for i := 0; i < WarehousePageSize; i++ {
		slot := uint8(page*WarehousePageSize + i)
		cx, cy, ok := WarehouseCell(page, slot)
		if ok && x >= cx && x < cx+32 && y >= cy && y < cy+32 {
			return slot, true
		}
	}
	return 0, false
}
func WarehouseTab(x, y int) int {
	if x >= 11 && x < 323 && y >= 114 && y < 142 {
		return (x - 11) / 52
	}
	return -1
}

func (v *Warehouse) Update(in *platform.Input, w, h, page int) (int, bool) {
	x, y := v.Origin(w, h)
	v.close.OriginX, v.close.OriginY = x, y
	closed := v.close.Update(in)
	v.hover = WarehouseTab(in.MouseX-x, in.MouseY-y)
	if in.Pressed {
		v.held = v.hover
	}
	if in.Clicked {
		if v.hover >= 0 && v.held == v.hover {
			page = v.hover
		}
		v.held = -1
	}
	return page, closed
}

// Draw shows both warehouses in bank.tga (0x45ffc0), the frame that matches the
// other windows. A title, only on the personal one, is drawn large on the grey
// bar over the tabs, like the titles baked into the other frames.
func (v *Warehouse) Draw(s render.QuadDrawer, f *Font, w, h, page int, portrait *render.Texture, title string) {
	x, y := v.Origin(w, h)
	s.Draw(v.frame, float32(x), float32(y), 512, 512, 0, 0, 1, 1, white)
	if portrait != nil {
		s.Draw(portrait, float32(x+7), float32(y+7), 64, 64, 0, 0, 1, 1, white)
	}
	if title != "" {
		tf := f
		if v.TitleFont != nil {
			tf = v.TitleFont
		}
		tx, ty := x+(WarehouseWidth-tf.Width(title))/2, y+78
		tf.DrawOutlined(s, title, tx, ty, white)
		tf.Draw(s, title, tx+1, ty, white, 0)
	}
	for i := 0; i < 6; i++ {
		sheet, dy, gx, gu := 1, 120, 16, float32(.5)
		if i == page {
			sheet, dy, gx, gu = 0, 114, 14, 0
		}
		u := float32(0)
		if i == v.hover {
			u = .5
		}
		s.Draw(v.tabs[sheet], float32(x+11+i*52), float32(y+dy), 64, 32, u, float32(i)/8, u+.5, float32(i+1)/8, white)
		s.Draw(v.bag, float32(x+11+i*52+gx), float32(y+dy), 32, 32, gu, 0, gu+.5, 1, white)
	}
	v.close.OriginX, v.close.OriginY = x, y
	v.close.Draw(s)
}

// FreeAt reports whether a press at the absolute point is empty frame
// background (0x45fc50 drags the whole frame after cells, tabs and close).
func (v *Warehouse) FreeAt(mx, my, w, h int) bool {
	x, y := v.Origin(w, h)
	rx, ry := mx-x, my-y
	for page := 0; page < 6; page++ {
		if _, ok := WarehouseHit(rx, ry, page); ok {
			return false
		}
	}
	return WarehouseTab(rx, ry) < 0 && !(rx >= 309 && rx < 331 && ry >= 5 && ry < 27)
}
