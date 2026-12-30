package data

import "slices"

// Versions are the releases of Java Edition of each protocol number, oldest
// first, supported by the guilan or not. Snapshots are not listed.
//
// The numbering restarted at 1.7.2: see PreNetty for what came before. Do not
// modify the lists.
var Versions = map[int32][]string{
	4:   {"1.7.2", "1.7.4", "1.7.5"},
	5:   {"1.7.6", "1.7.7", "1.7.8", "1.7.9", "1.7.10"},
	47:  {"1.8", "1.8.1", "1.8.2", "1.8.3", "1.8.4", "1.8.5", "1.8.6", "1.8.7", "1.8.8", "1.8.9"},
	107: {"1.9"},
	108: {"1.9.1"},
	109: {"1.9.2"},
	110: {"1.9.3", "1.9.4"},
	210: {"1.10", "1.10.1", "1.10.2"},
	315: {"1.11"},
	316: {"1.11.1", "1.11.2"},
	335: {"1.12"},
	338: {"1.12.1"},
	340: {"1.12.2"},
	393: {"1.13"},
	401: {"1.13.1"},
	404: {"1.13.2"},
	477: {"1.14"},
	480: {"1.14.1"},
	485: {"1.14.2"},
	490: {"1.14.3"},
	498: {"1.14.4"},
	573: {"1.15"},
	575: {"1.15.1"},
	578: {"1.15.2"},
	735: {"1.16"},
	736: {"1.16.1"},
	751: {"1.16.2"},
	753: {"1.16.3"},
	754: {"1.16.4", "1.16.5"},
	755: {"1.17"},
	756: {"1.17.1"},
	757: {"1.18", "1.18.1"},
	758: {"1.18.2"},
	759: {"1.19"},
	760: {"1.19.1", "1.19.2"},
	761: {"1.19.3"},
	762: {"1.19.4"},
	763: {"1.20", "1.20.1"},
	764: {"1.20.2"},
	765: {"1.20.3", "1.20.4"},
	766: {"1.20.5", "1.20.6"},
	767: {"1.21", "1.21.1"},
	768: {"1.21.2", "1.21.3"},
	769: {"1.21.4"},
	770: {"1.21.5"},
	771: {"1.21.6"},
	772: {"1.21.7", "1.21.8"},
	773: {"1.21.9", "1.21.10"},
	774: {"1.21.11"},
	775: {"26.1", "26.1.1", "26.1.2"},
	776: {"26.2"},
	777: {"26.3"},
	778: {"26.4"},
	779: {"26.4.1"},
}

// PreNetty are the releases before 1.7.2 and their protocol numbers. They are
// apart because the numbers repeat later ones: 47 is both 1.4.2 and 1.8. No
// client of these can join.
var PreNetty = map[string]int32{
	"1.0": 22, "1.1": 23,
	"1.2.1": 28, "1.2.2": 28, "1.2.3": 28, "1.2.4": 29, "1.2.5": 29,
	"1.3.1": 39, "1.3.2": 39,
	"1.4.2": 47, "1.4.4": 49, "1.4.5": 49, "1.4.6": 51, "1.4.7": 51,
	"1.5": 60, "1.5.1": 60, "1.5.2": 61,
	"1.6.1": 73, "1.6.2": 74, "1.6.4": 78,
}

var protocols = func() map[string]int32 {
	m := map[string]int32{}
	for name, p := range PreNetty {
		m[name] = p
	}
	for p, names := range Versions {
		for _, name := range names {
			m[name] = p
		}
	}
	return m
}()

// Protocol is the protocol number of a release, such as "1.20.5"; false if
// there is no such release. The other way around is Versions.
func Protocol(version string) (int32, bool) {
	p, ok := protocols[version]
	return p, ok
}

// Releases lists every release since 1.7.2, oldest first.
func Releases() []string {
	var numbers []int32
	for p := range Versions {
		numbers = append(numbers, p)
	}
	slices.Sort(numbers)
	var names []string
	for _, p := range numbers {
		names = append(names, Versions[p]...)
	}
	return names
}
