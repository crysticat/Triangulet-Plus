package main

import _ "embed"

// Nunito is bundled so the Windows UI and Mac dashboard can use it offline.
// Source: https://github.com/googlefonts/nunito
// License: SIL Open Font License 1.1 (assets/Nunito-OFL.txt)

//go:embed assets/Nunito-Variable.ttf
var nunitoFontData []byte
