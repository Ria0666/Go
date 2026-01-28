package yamlembed

import (
	"strings"
)

type Foo struct {
	A string `yaml:"aa"`
	p int64  `yaml:"-"`
}

type Bar struct {
	B      string   `yaml:"b"`
	UpperB string   `yaml:"-"`
	OI     []string `yaml:"oi,omitempty"`
	F      []any    `yaml:"f,flow,omitempty"`
	I      int64    `yaml:"-"`
}

func (b *Bar) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var raw struct {
		B  string   `yaml:"b"`
		OI []string `yaml:"oi"`
		F  []any    `yaml:"f"`
	}
	if err := unmarshal(&raw); err != nil {
		return err
	}
	b.B = raw.B
	b.OI = raw.OI
	b.F = raw.F
	b.UpperB = strings.ToUpper(b.B)
	return nil
}

type Baz struct {
	Foo `yaml:",inline"`
	Bar `yaml:",inline"`
}

func (bz *Baz) UnmarshalYAML(unmarshal func(interface{}) error) error {
	if err := unmarshal(&bz.Foo); err != nil {
		return err
	}
	return unmarshal(&bz.Bar)
}
