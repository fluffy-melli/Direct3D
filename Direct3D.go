package Direct3D

import (
	"image"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/gonutz/d3d9"
	"golang.org/x/sys/windows"
)

type WNDCLASS struct {
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     windows.Handle
	hIcon         windows.Handle
	hCursor       windows.Handle
	hbrBackground windows.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
}

type MSG struct {
	hwnd    windows.HWND
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
}

type BITMAPINFOHEADER struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type BITMAPINFO struct {
	bmiHeader BITMAPINFOHEADER
	bmiColors [1]uint32
}

type Vertex struct {
	X, Y, Z float32
	Rhw     float32
	Color   uint32
	U, V    float32
}

type Rect struct {
	Left, Top, Right, Bottom int32
}

type Render struct {
	WindowProc   func(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr
	Window       windows.HWND
	D3d9Obj      *d3d9.Direct3D
	Device       *d3d9.Device
	quadVertices [4]Vertex
	LastTexture  *d3d9.Texture
	Texture      *d3d9.Texture
	ClassName    string
	LastDx       int
	LastDy       int
	LastAx       int
	LastAy       int
	Dx           int
	Dy           int
	Ax           int
	Ay           int
}

func New(className string) *Render {
	render := &Render{
		ClassName: className,
	}
	return render
}

func (s *Render) ModuleHandle() windows.Handle {
	handle, _, _ := ProcGetModuleHandle.Call(0)
	return windows.Handle(handle)
}

func (s *Render) ScreenSize() (int, int) {
	width, _, _ := ProcGetSystemMetrics.Call(0)
	height, _, _ := ProcGetSystemMetrics.Call(1)
	return int(width), int(height)
}

func (s *Render) ClearGDI() {
	if s.Window == 0 {
		return
	}
	hdc, _, _ := ProcGetWindowDC.Call(uintptr(s.Window))
	if hdc == 0 {
		return
	}
	defer ProcReleaseDC.Call(uintptr(s.Window), hdc)

	width, height := s.ScreenSize()
	brush, _, _ := ProcCreateSolidBrush.Call(uintptr(TRANSPARENT_COLOR))
	if brush != 0 {
		rect := Rect{0, 0, int32(width), int32(height)}
		ProcFillRect.Call(hdc, uintptr(unsafe.Pointer(&rect)), brush)
		ProcDeleteObject.Call(brush)
	}
	ProcInvalidateRect.Call(uintptr(s.Window), 0, 1)
}

func (s *Render) initD3D9() error {
	var err error
	s.D3d9Obj, err = d3d9.Create(d3d9.SDK_VERSION)
	if err != nil {
		return err
	}

	width, height := s.ScreenSize()
	pp := d3d9.PRESENT_PARAMETERS{
		Windowed:               1,
		SwapEffect:             d3d9.SWAPEFFECT_DISCARD,
		BackBufferFormat:       d3d9.FMT_UNKNOWN,
		BackBufferWidth:        uint32(width),
		BackBufferHeight:       uint32(height),
		HDeviceWindow:          d3d9.HWND(s.Window),
		EnableAutoDepthStencil: 0,
		Flags:                  d3d9.PRESENTFLAG_LOCKABLE_BACKBUFFER,
	}
	pp.PresentationInterval = d3d9.PRESENT_INTERVAL_ONE

	s.Device, _, err = s.D3d9Obj.CreateDevice(
		d3d9.ADAPTER_DEFAULT,
		d3d9.DEVTYPE_HAL,
		d3d9.HWND(s.Window),
		d3d9.CREATE_HARDWARE_VERTEXPROCESSING,
		pp,
	)
	if err != nil {
		s.Device, _, err = s.D3d9Obj.CreateDevice(
			d3d9.ADAPTER_DEFAULT,
			d3d9.DEVTYPE_HAL,
			d3d9.HWND(s.Window),
			d3d9.CREATE_SOFTWARE_VERTEXPROCESSING,
			pp,
		)
		if err != nil {
			return err
		}
	}

	s.Device.SetRenderState(d3d9.RS_CULLMODE, d3d9.CULL_NONE)
	s.Device.SetRenderState(d3d9.RS_LIGHTING, 0)
	s.Device.SetRenderState(d3d9.RS_ZENABLE, 0)
	s.Device.SetRenderState(d3d9.RS_ALPHABLENDENABLE, 1)
	s.Device.SetRenderState(d3d9.RS_SRCBLEND, d3d9.BLEND_SRCALPHA)
	s.Device.SetRenderState(d3d9.RS_DESTBLEND, d3d9.BLEND_INVSRCALPHA)

	s.Device.SetTextureStageState(0, d3d9.TSS_COLOROP, d3d9.TOP_SELECTARG1)
	s.Device.SetTextureStageState(0, d3d9.TSS_COLORARG1, d3d9.TA_TEXTURE)
	s.Device.SetTextureStageState(0, d3d9.TSS_ALPHAOP, d3d9.TOP_MODULATE)
	s.Device.SetTextureStageState(0, d3d9.TSS_ALPHAARG1, d3d9.TA_TEXTURE)
	s.Device.SetTextureStageState(0, d3d9.TSS_ALPHAARG2, d3d9.TA_DIFFUSE)
	s.Device.SetSamplerState(0, d3d9.SAMP_MINFILTER, d3d9.TEXF_LINEAR)
	s.Device.SetSamplerState(0, d3d9.SAMP_MAGFILTER, d3d9.TEXF_LINEAR)
	s.Device.SetFVF(CUSTOM_FVF)

	return nil
}

func (s *Render) SetImage(img image.Image) error {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	texture, err := s.Device.CreateTexture(uint(width), uint(height), 1, 0, d3d9.FMT_A8R8G8B8, d3d9.POOL_MANAGED, 0)
	if err != nil {
		return err
	}

	rect, err := texture.LockRect(0, nil, 0)
	if err != nil {
		texture.Release()
		return err
	}
	defer texture.UnlockRect(0)

	pixels := unsafe.Slice((*byte)(unsafe.Pointer(rect.PBits)), height*int(rect.Pitch))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := img.At(x+bounds.Min.X, y+bounds.Min.Y)
			r, g, b, a := c.RGBA()
			offset := y*int(rect.Pitch) + x*4
			pixels[offset] = uint8(b >> 8)
			pixels[offset+1] = uint8(g >> 8)
			pixels[offset+2] = uint8(r >> 8)
			pixels[offset+3] = uint8(a >> 8)
		}
	}

	if s.Texture != nil {
		s.Texture.Release()
	}
	s.Texture = texture
	s.Dx = width
	s.Dy = height

	return s.Render()
}

func (s *Render) Render() d3d9.Error {
	if s.Texture != nil &&
		s.Texture == s.LastTexture &&
		s.Ax == s.LastAx && s.Ay == s.LastAy &&
		s.Dx == s.LastDx && s.Dy == s.LastDy {
		return nil
	}

	if err := s.Device.TestCooperativeLevel(); err != nil {
		return err
	}
	if err := s.Device.Clear(nil, d3d9.CLEAR_TARGET, d3d9.ColorRGBA(0, 0, 0, 0), 1.0, 0); err != nil {
		return err
	}
	if err := s.Device.BeginScene(); err != nil {
		return err
	}
	if s.Texture != nil {
		if err := s.Device.SetTexture(0, s.Texture); err != nil {
			return err
		}
	}

	s.quadVertices[0] = Vertex{X: float32(s.Ax), Y: float32(s.Ay), Z: 0, Rhw: 1, Color: 0xFFFFFFFF, U: 0, V: 0}
	s.quadVertices[1] = Vertex{X: float32(s.Ax + s.Dx), Y: float32(s.Ay), Z: 0, Rhw: 1, Color: 0xFFFFFFFF, U: 1, V: 0}
	s.quadVertices[2] = Vertex{X: float32(s.Ax), Y: float32(s.Ay + s.Dy), Z: 0, Rhw: 1, Color: 0xFFFFFFFF, U: 0, V: 1}
	s.quadVertices[3] = Vertex{X: float32(s.Ax + s.Dx), Y: float32(s.Ay + s.Dy), Z: 0, Rhw: 1, Color: 0xFFFFFFFF, U: 1, V: 1}

	if err := s.Device.DrawPrimitiveUP(d3d9.PT_TRIANGLESTRIP, 2, uintptr(unsafe.Pointer(&s.quadVertices[0])), uint(unsafe.Sizeof(Vertex{}))); err != nil {
		return err
	}

	if err := s.Device.EndScene(); err != nil {
		return err
	}

	s.LastTexture = s.Texture
	s.LastAx, s.LastAy = s.Ax, s.Ay
	s.LastDx, s.LastDy = s.Dx, s.Dy

	return s.Device.Present(nil, nil, 0, nil)
}

func (s *Render) INIT() error {
	runtime.LockOSThread()
	hInstance := s.ModuleHandle()
	classNamePtr, _ := windows.UTF16PtrFromString(s.ClassName)

	wndClass := WNDCLASS{
		lpfnWndProc:   syscall.NewCallback(s.WindowProc),
		hInstance:     hInstance,
		lpszClassName: classNamePtr,
	}
	ProcRegisterClass.Call(uintptr(unsafe.Pointer(&wndClass)))

	width, height := s.ScreenSize()
	ret, _, _ := ProcCreateWindowEx.Call(
		uintptr(WS_EX_TOPMOST|WS_EX_LAYERED|WS_EX_NOACTIVATE),
		uintptr(unsafe.Pointer(classNamePtr)),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Overlay"))),
		uintptr(WS_POPUP|WS_VISIBLE),
		0, 0,
		uintptr(width), uintptr(height),
		0, 0, uintptr(hInstance), 0,
	)
	s.Window = windows.HWND(ret)

	if err := s.initD3D9(); err != nil {
		return err
	}

	ProcSetWindowPos.Call(uintptr(s.Window), ^uintptr(0), 0, 0, 0, 0, 0x0001|0x0002|0x0010)
	ProcSetLayeredWindowAttributes.Call(uintptr(s.Window), TRANSPARENT_COLOR, 255, LWA_COLORKEY|LWA_ALPHA)
	ProcShowWindow.Call(uintptr(s.Window), SW_SHOW)
	ProcUpdateWindow.Call(uintptr(s.Window))

	return nil
}

func (s *Render) Run() {
	var msg MSG
	for {
		ret, _, _ := ProcGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 || ret == ^uintptr(0) {
			break
		}
		ProcTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		ProcDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
		time.Sleep(time.Millisecond * 16)
	}
	s.Release()
}

func (s *Render) Release() {
	if s.Texture != nil {
		s.Texture.Release()
		s.Texture = nil
	}
	if s.LastTexture != nil && s.LastTexture != s.Texture {
		s.LastTexture.Release()
		s.LastTexture = nil
	}
	if s.Device != nil {
		s.Device.Release()
		s.Device = nil
	}
	if s.D3d9Obj != nil {
		s.D3d9Obj.Release()
		s.D3d9Obj = nil
	}
}
