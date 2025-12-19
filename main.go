package main

import (
	"fmt"
	"strconv"
	"unsafe"

	"syscall"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
)

const (
	SPI_GETMOUSESPEED  = 0x0070
	SPI_SETMOUSESPEED  = 0x0071
	SPIF_UPDATEINIFILE = 0x01
	SPIF_SENDCHANGE    = 0x02
)

func getMouseSpeed() (uint32, error) {
	var mouseSpeed uint32
	ret, _, err := procSystemParametersInfo.Call(
		uintptr(SPI_GETMOUSESPEED),
		uintptr(0),
		uintptr(unsafe.Pointer(&mouseSpeed)),
		uintptr(0),
	)
	if ret == 0 {
		return 0, err
	}

	return mouseSpeed, nil
}

func setMouseSpeed(speed int) error {
	ret, _, err := procSystemParametersInfo.Call(
		uintptr(SPI_SETMOUSESPEED),
		uintptr(0),
		uintptr(speed),
		uintptr(uint32(SPIF_UPDATEINIFILE|SPIF_SENDCHANGE)),
	)
	if ret == 0 {
		return err
	}
	return nil
}

func setMouseSpeedExternal(input *walk.LineEdit, label *walk.Label) {
	inputText := input.Text()
	inputTextValue, err := strconv.Atoi(inputText)
	if err != nil {
		label.SetText("enter number 1-20")
	} else {
		clampedInput := max(1, min(inputTextValue, 20))
		if err := setMouseSpeed(clampedInput); err != nil {
			label.SetText("could not set pointer speed")
		} else {
			label.SetText("pointer speed: " + strconv.Itoa(clampedInput) + "/20")
		}
	}
}

func main() {
	mouseSpeed, err := getMouseSpeed()
	if err != nil {
		walk.MsgBox(nil, "error", err.Error(), walk.MsgBoxIconError)
		return
	}

	var input *walk.LineEdit
	var label *walk.Label

	MainWindow{
		Title:  "pointer speed",
		Size:   Size{Width: 300, Height: 100},
		Layout: VBox{},
		Children: []Widget{
			Label{
				Text:     fmt.Sprintf("pointer speed: %s/20", strconv.Itoa(int(mouseSpeed))),
				AssignTo: &label,
			},
			LineEdit{
				AssignTo: &input,
				OnKeyDown: func(key walk.Key) {
					if key == walk.KeyReturn {
						setMouseSpeedExternal(input, label)
					}
				},
			},
			PushButton{
				Text: "set",
				OnClicked: func() {
					setMouseSpeedExternal(input, label)
				},
			},
		},
	}.Run()
}
