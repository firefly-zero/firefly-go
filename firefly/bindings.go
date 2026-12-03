package firefly

import "unsafe"

// -- GRAPHICS -- //

//go:wasmimport graphics clear_screen
func clearScreen(c int32)

//go:wasmimport graphics set_color
func setColor(c, r, g, b int32)

//go:wasmimport graphics replace_color
func replaceColor(cOld, cNew int32)

//go:wasmimport graphics swap_color
func swapColors(c1, c2 int32)

//go:wasmimport graphics flip_x
func flipX()

//go:wasmimport graphics flip_y
func flipY()

//go:wasmimport graphics draw_point
func drawPoint(x, y, c int32)

//go:wasmimport graphics draw_line
func drawLine(x1, y1, x2, y2, c, sw int32)

//go:wasmimport graphics draw_rect
func drawRect(x, y, w, h, fc, sc, sw int32)

//go:wasmimport graphics draw_rounded_rect
func drawRoundedRect(x, y, w, h, cw, ch, fc, sc, sw int32)

//go:wasmimport graphics draw_circle
func drawCircle(x, y, d, fc, sc, sw int32)

//go:wasmimport graphics draw_ellipse
func drawEllipse(x, y, w, h, fc, sc, sw int32)

//go:wasmimport graphics draw_triangle
func drawTriangle(x1, y1, x2, y2, x3, y3, fc, sc, sw int32)

//go:wasmimport graphics draw_arc
func drawArc(x, y, d int32, ast, asw float32, fc, sc, sw int32)

//go:wasmimport graphics draw_sector
func drawSector(x, y, d int32, ast, asw float32, fc, sc, sw int32)

//go:wasmimport graphics draw_text
func drawText(
	textPtr unsafe.Pointer, textLen uint32,
	fontPtr unsafe.Pointer, fontLen uint32,
	x, y, color int32,
)

//go:wasmimport graphics draw_qr
func drawQR(
	textPtr unsafe.Pointer, textLen uint32,
	x, y, black, white int32,
)

//go:wasmimport graphics draw_image
func drawImage(ptr unsafe.Pointer, size uint32, x, y int32)

//go:wasmimport graphics draw_sub_image
func drawSubImage(
	ptr unsafe.Pointer, size uint32,
	x, y, subX, subY int32, subWidth, subHeight uint32,
)

//go:wasmimport graphics draw_sub_tile
func drawSubTile(
	ptr unsafe.Pointer,
	size uint32,
	// Screen area to fill.
	x int32,
	y int32,
	w uint32,
	h uint32,
	// Image sub-region to use.
	subX int32,
	subY int32,
	subWidth uint32,
	subHeight uint32,
)

//go:wasmimport graphics draw_nine_slice
func drawNineSlice(
	ptr unsafe.Pointer,
	size uint32,
	// Screen area to fill.
	x int32,
	y int32,
	w uint32,
	h uint32,
	// The area of the middle square on the image.
	midX int32,
	midY int32,
	midWidth uint32,
	midHeight uint32,
)

//go:wasmimport graphics set_canvas
func setCanvas(ptr unsafe.Pointer, size uint32)

//go:wasmimport graphics unset_canvas
func unsetCanvas()

// -- INPUT -- //

//go:wasmimport input read_pad
func readPad(player uint32) int32

//go:wasmimport input read_buttons
func readButtons(player uint32) uint32

// -- FS -- //

//go:wasmimport fs get_file_size
func getFileSize(pathPtr unsafe.Pointer, pathLen uint32) uint32

//go:wasmimport fs load_file
func loadFile(
	pathPtr unsafe.Pointer, pathLen uint32,
	bufPtr unsafe.Pointer, bufLen uint32,
) uint32

//go:wasmimport fs dump_file
func dumpFile(
	pathPtr unsafe.Pointer, pathLen uint32,
	bufPtr unsafe.Pointer, bufLen uint32,
) uint32

//go:wasmimport fs remove_file
func removeFile(pathPtr unsafe.Pointer, pathLen uint32)

// -- NET -- //

//go:wasmimport net get_me
func getMe() uint32

//go:wasmimport net get_peers
func getPeers() uint32

//go:wasmimport net save_stash
func saveStash(peerID uint32, bufPtr unsafe.Pointer, bufLen uint32)

//go:wasmimport net load_stash
func loadStash(peerID uint32, bufPtr unsafe.Pointer, bufLen uint32) uint32

// -- STATS -- //

//go:wasmimport stats add_progress
func addProgress(peerID, badgeID uint32, val int32) uint32

//go:wasmimport stats add_score
func addScore(peerID, boardID uint32, val int32) int32

// -- MENU -- //

//go:wasmimport menu add_menu_item
func addMenuItem(index uint32, ptr unsafe.Pointer, size uint32)

//go:wasmimport menu remove_menu_item
func removeMenuItem(index uint32)

//go:wasmimport menu open_menu
func openMenu()

// -- MISC -- //

//go:wasmimport misc log_debug
func logDebug(ptr unsafe.Pointer, size uint32)

//go:wasmimport misc log_error
func logError(ptr unsafe.Pointer, size uint32)

//go:wasmimport misc set_seed
func setSeed(seed uint32)

//go:wasmimport misc get_random
func getRandom() uint32

//go:wasmimport misc get_time
func getTime() uint64

//go:wasmimport misc get_name
func getName(index uint32, ptr unsafe.Pointer) uint32

//go:wasmimport misc get_settings
func getSettings(index uint32) uint64

//go:wasmimport misc restart
func restart()

//go:wasmimport misc quit
func quit()
