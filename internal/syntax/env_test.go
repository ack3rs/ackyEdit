package syntax

import "testing"

// render maps kinds to letters so expectations are readable:
// .=plain x=export K=key v=value s=string $=var #=comment !=error
func render(line string) string {
	letters := map[Kind]byte{Plain: '.', Export: 'x', Key: 'K', Value: 'v', String: 's', Var: '$', Comment: '#', Error: '!'}
	ks := Env([]rune(line))
	out := make([]byte, len(ks))
	for i, k := range ks {
		out[i] = letters[k]
	}
	return string(out)
}

func TestEnv(t *testing.T) {
	cases := []struct{ in, want string }{
		{"# hello", "#######"},
		{"  # hi", "..####"},
		{"A=b", "K.v"},
		{"export DB=x", "xxxxxx.KK.v"},
		{`P="a # b"`, "K.sssssss"},
		{`P="a${X}b"`, "K.ss$$$$ss"},
		{"U=http://$HOST/x", "K.vvvvvvv$$$$$vv"},
		{"A=b # c", "K.vv###"},
		{"c.text = #AAAAAA on #0000AA", "KKKKKK...vvvvvvvvvvvvvvvvvv"},
		{"NOEQUALS", "!!!!!!!!"},
		{"1BAD=x", "!!!!!!"},
		{`Q="open`, "K.!!!!!"},
		{`Q='x' y`, "K.sss.!"},
		{"", ""},
	}
	for _, c := range cases {
		if got := render(c.in); got != c.want {
			t.Errorf("%q:\n got  %s\n want %s", c.in, got, c.want)
		}
	}
}

func TestIsEnvFile(t *testing.T) {
	for p, want := range map[string]bool{
		".env": true, "/x/.env.local": true, "prod.env": true, "/home/u/.ackyedit": true,
		"env.txt": false, "main.go": false,
	} {
		if IsEnvFile(p) != want {
			t.Errorf("%s: want %v", p, want)
		}
	}
}
