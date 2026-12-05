//go:build !wasm

package avatar

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

func (a *Avatar) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(a).
		Root(
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
		).
		Part(PartBody, widgetstyle.Breathe()).
		Part(PartEyes, widgetstyle.Blink()).
		Part(PartGreetHand, widgetstyle.Wave()).
		Part(PartTalkHands, widgetstyle.Wave()).
		Part(PartMouthA, widgetstyle.Frame(0, 3, widgetstyle.CadenceFast)).
		Part(PartMouthO, widgetstyle.Frame(1, 3, widgetstyle.CadenceFast)).
		Part(PartMouthRest, widgetstyle.Frame(2, 3, widgetstyle.CadenceFast)).
		Part(PartHandA, widgetstyle.Frame(0, 2, widgetstyle.CadenceFast)).
		Part(PartHandO, widgetstyle.Frame(1, 2, widgetstyle.CadenceFast)).
		Part(PartSpeechA, widgetstyle.Frame(0, 2, widgetstyle.CadenceFast)).
		Part(PartSpeechO, widgetstyle.Frame(1, 2, widgetstyle.CadenceFast)).
		Part(PartDot1, widgetstyle.Frame(0, 3, widgetstyle.CadenceSlow)).
		Part(PartDot2, widgetstyle.Frame(1, 3, widgetstyle.CadenceSlow)).
		Part(PartDot3, widgetstyle.Frame(2, 3, widgetstyle.CadenceSlow)).
		Part(PartZzz1, widgetstyle.Frame(0, 3, widgetstyle.CadenceSlow)).
		Part(PartZzz2, widgetstyle.Frame(1, 3, widgetstyle.CadenceSlow)).
		Part(PartZzz3, widgetstyle.Frame(2, 3, widgetstyle.CadenceSlow)).
		Part(PartSound1, widgetstyle.Frame(0, 3, widgetstyle.CadenceSlow)).
		Part(PartSound2, widgetstyle.Frame(1, 3, widgetstyle.CadenceSlow)).
		Part(PartSound3, widgetstyle.Frame(2, 3, widgetstyle.CadenceSlow)).
		Stylesheet()
}
