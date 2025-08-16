
This package is a **Direct3D9 overlay renderer** written in Go.  
**It allows you to easily draw images on top of the Windows screen**, which can be extended to implement fonts, shapes, animations, and various other elements.

> [!WARNING]  
> You must always set `WindowProc`.  
> For proper operation, events such as `WM_PAINT` and `WM_DESTROY` must be handled manually within the message loop.

---

```go
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"os"
	"time"

	"github.com/fluffy-melli/Direct3D"
	"golang.org/x/sys/windows"
)

func main() {
	direct3D := Direct3D.New("GIF")
	direct3D.WindowProc = func(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
		switch msg {
		case Direct3D.WM_PAINT:
			err := direct3D.Render()
			if err != nil {
				return uintptr(err.Code())
			}
			return 0
		case Direct3D.WM_DESTROY:
			Direct3D.ProcPostQuitMessage.Call(0)
			return 0
		}
		ret, _, _ := Direct3D.ProcDefWindowProc.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
		return ret
	}
	direct3D.INIT()

	file, err := os.Open("./example.gif")
	if err != nil {
		panic(err)
	}
    
	g, err := gif.DecodeAll(file)
	if err != nil {
		panic(err)
	}
	file.Close()

	canvas := image.NewRGBA(g.Image[0].Bounds())
	transparent := &image.Uniform{C: color.Transparent}

	direct3D.Ax = 0
	direct3D.Ay = 0

	go func() {
		frame := 0
		for {
			draw.Draw(canvas, canvas.Bounds(), transparent, image.Point{}, draw.Src)
			draw.Draw(canvas, canvas.Bounds(), g.Image[frame], image.Point{}, draw.Over)

			direct3D.SetImage(canvas)

			delay := time.Duration(g.Delay[frame]) * 10 * time.Millisecond
			if delay <= 0 {
				delay = 100 * time.Millisecond
			}
			time.Sleep(delay)

			frame++
			if frame >= len(g.Image) {
				frame = 0
			}
		}
	}()

	direct3D.Run()
}
```
