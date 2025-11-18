package main

import (
	"fmt"
	"time"

	"github.com/go-vgo/robotgo"
	hook "github.com/robotn/gohook"
)

var Unomal_key = map[uint16]string{ //特殊字符需要单独处理
	8:   "[Back]",
	9:   "[Tab]",
	10:  "[Shift]",
	13:  "[Enter]",
	17:  "[Ctrl]",
	18:  "[Alt]",
	20:  "[CAPS LOCK]", //CAPS LOCK
	27:  "[Esc]",
	32:  "[SPACE]", //SPACE
	33:  "[PageUp]",
	34:  "[PageDown]",
	35:  "[End]",
	36:  "[Home]",
	37:  "[Left]",
	38:  "[Up]",
	39:  "[Right]",
	40:  "[Down]",
	41:  "[Select]",
	42:  "[Print]",
	43:  "[Execute]",
	44:  "[PrintScreen]",
	45:  "[Insert]",
	46:  "[Delete]",
	47:  "[Help]",
	91:  "[Windows]",
	92:  "[Windows]",
	93:  "[Applications]",
	95:  "[Sleep]",
	108: "[Separator]",
	111: "[Divide]",
	112: "[F1]",
	113: "[F2]",
	114: "[F3]",
	115: "[F4]",
	116: "[F5]",
	117: "[F6]",
	118: "[F7]",
	119: "[F8]",
	120: "[F9]",
	121: "[F10]",
	122: "[F11]",
	123: "[F12]",
	144: "[NumLock]",
	145: "[ScrollLock]",
	160: "[LShift]", //LShift
	161: "[RShift]", //RShift
	162: "[Ctrl]",
	163: "[Ctrl]",
	164: "[Alt]", //LeftMenu
	165: "[RightMenu]",
}

func ListenKeylogger() {
	quitChan := make(chan struct{})
	go client(quitChan)
	fmt.Println("--- Please press ctrl + shift + q to stop hook ---")
	hook.Register(hook.KeyDown, []string{"q", "ctrl", "shift"}, func(e hook.Event) { 
		fmt.Println("ctrl-shift-q")
		hook.End()
	})

	hook.Register(hook.KeyDown, []string{"f8"}, func(e hook.Event) { 
		quitChan <- struct{}{}
	})

	s := hook.Start() 
	<-hook.Process(s) 
}

func client(IsStop chan struct{}) {
	enabled := false
	// Main loop
	for {
		select {
		case <-IsStop:
			enabled = !enabled
		default:
			if enabled {
				robotgo.Click()
				time.Sleep(50 * time.Millisecond)
			} else {
				time.Sleep(500 * time.Millisecond)
			}
		}
	}
}

func ListenKeylogger2() {
	evChan := hook.Start()
	defer hook.End()

	for e := range evChan {

		tmpstr := ""
		if v, ok := Unomal_key[e.Rawcode]; ok {
			tmpstr = v
			if e.Kind == hook.KeyHold {
				fmt.Printf("%v\t:%s\n", e, tmpstr)
			}
		} else {
			if e.Kind == hook.KeyDown {
				tmpstr = fmt.Sprintf("%c", e.Keychar)
				fmt.Printf("%v\t:%s\n", e, tmpstr)
				continue
			}
		}
	}
}

func main() {
	ListenKeylogger()
	//F*,insert,delete,win,ctrl,alt,shift,CAPS lock,
	//ListenKeylogger2()
}
