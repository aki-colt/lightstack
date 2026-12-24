package settings

import "errors"

func (d Device) Appearance() string {
	if d.key != "" {
		switch v := read(d.key + "-theme"); v {
		case "light", "dark":
			return v
		}
	}
	return "system"
}
func (d Device) SaveAppearance(value string) error {
	if d.key == "" || value != "light" && value != "dark" && value != "system" {
		return errors.New("invalid appearance")
	}
	return write(d.key+"-theme", value)
}
