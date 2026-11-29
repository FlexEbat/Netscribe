package api

import (
	"errors"
	"net"
	"net/netip"
	"strings"
	"unicode/utf8"

	"github.com/FlexEbat/Netscribe/internal/model"
)

// Limits of manual input (section 8 of the spec).
const (
	maxLabelRunes = 100
	maxNotesRunes = 2000
	maxPortRunes  = 64
	maxHostRunes  = 255
)

// The messages are one line of English each, as section 8 lists them. The few that the
// list does not name are marked.
var (
	errIPInvalid     = errors.New("ip is not valid")
	errIP6Invalid    = errors.New("ip6 is not a valid IPv6 address")
	errMACInvalid    = errors.New("mac is not valid")
	errNoIdentity    = errors.New("device has no ip, mac or label")
	errLabelLong     = errors.New("label is longer than 100 characters")
	errNotesLong     = errors.New("notes are longer than 2000 characters")
	errHostnameLong  = errors.New("hostname is longer than 255 characters") // not in the list of section 8
	errKindUnknown   = errors.New("kind is unknown")
	errSelfLink      = errors.New("link connects a device to itself")
	errPortLong      = errors.New("port is longer than 64 characters") // not in the list of section 8
	errVersionNeeded = errors.New("version is required")               // not in the list of section 8
)

// normalizeIP accepts an empty string or an IP address and returns it in canonical form.
func normalizeIP(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil || a.Zone() != "" {
		return "", errIPInvalid
	}
	return a.Unmap().String(), nil
}

// normalizeIP6 accepts an empty string or an IPv6 address, without a zone and not in the
// IPv4-mapped form, and returns it in the canonical form of RFC 5952.
func normalizeIP6(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil || a.Zone() != "" || !a.Is6() || a.Is4In6() {
		return "", errIP6Invalid
	}
	return a.String(), nil
}

// normalizeMAC accepts an empty string or an EUI-48 address in any common notation and
// returns it in lower case with colons.
func normalizeMAC(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	hw, err := net.ParseMAC(s)
	if err != nil || len(hw) != 6 {
		return "", errMACInvalid
	}
	return hw.String(), nil
}

// cleanLabel removes control characters, which have no place in a name, and trims it.
func cleanLabel(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if model.UnsafeRune(r) {
			return -1
		}
		return r
	}, s))
}

// cleanNotes keeps line breaks and tabs and removes the other control characters.
func cleanNotes(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if model.UnsafeRune(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, strings.ReplaceAll(s, "\r\n", "\n")))
}

func validLabel(s string) error {
	if utf8.RuneCountInString(s) > maxLabelRunes {
		return errLabelLong
	}
	return nil
}

func validNotes(s string) error {
	if utf8.RuneCountInString(s) > maxNotesRunes {
		return errNotesLong
	}
	return nil
}

type deviceBody struct {
	MAC           string              `json:"mac"`
	IP            string              `json:"ip"`
	IP6           string              `json:"ip6"`
	Hostname      string              `json:"hostname"`
	Label         string              `json:"label"`
	Notes         string              `json:"notes"`
	Kind          string              `json:"kind"`
	Owner         string              `json:"owner"`
	Location      string              `json:"location"`
	Serial        string              `json:"serial"`
	WarrantyUntil string              `json:"warrantyUntil"`
	Tags          []string            `json:"tags"`
	Fields        []model.DeviceField `json:"fields"`
}

// details checks what a person writes about a device. A missing list is an empty one.
func (b deviceBody) details() (model.Details, error) {
	var d model.Details
	var err error
	if d.Owner, err = model.CheckOwner(b.Owner); err != nil {
		return d, err
	}
	if d.Location, err = model.CheckLocation(b.Location); err != nil {
		return d, err
	}
	if d.Serial, err = model.CheckSerial(b.Serial); err != nil {
		return d, err
	}
	if d.WarrantyUntil, err = model.CheckWarranty(b.WarrantyUntil); err != nil {
		return d, err
	}
	if d.Tags, err = model.CheckTags(b.Tags); err != nil {
		return d, err
	}
	d.Fields, err = model.CheckFields(b.Fields)
	return d, err
}

// manualDevice validates the body of POST /api/devices.
func (b deviceBody) manualDevice() (model.ManualDevice, error) {
	mac, err := normalizeMAC(b.MAC)
	if err != nil {
		return model.ManualDevice{}, err
	}
	ip, err := normalizeIP(b.IP)
	if err != nil {
		return model.ManualDevice{}, err
	}
	ip6, err := normalizeIP6(b.IP6)
	if err != nil {
		return model.ManualDevice{}, err
	}
	if a, err := netip.ParseAddr(ip); err == nil && a.Is6() {
		// An IPv6 address typed into the ip field is the IPv6 address of the device.
		if ip6 != "" && ip6 != a.String() {
			return model.ManualDevice{}, errIPInvalid
		}
		ip, ip6 = "", a.String()
	}
	label, notes := cleanLabel(b.Label), cleanNotes(b.Notes)
	if mac == "" && ip == "" && ip6 == "" && label == "" {
		return model.ManualDevice{}, errNoIdentity
	}
	if err := validLabel(label); err != nil {
		return model.ManualDevice{}, err
	}
	if err := validNotes(notes); err != nil {
		return model.ManualDevice{}, err
	}
	hostname := cleanLabel(b.Hostname)
	if utf8.RuneCountInString(hostname) > maxHostRunes {
		return model.ManualDevice{}, errHostnameLong
	}
	kind := model.DeviceKind(b.Kind)
	if kind == "" {
		kind = model.KindUnknown
	}
	if !validKind(kind) {
		return model.ManualDevice{}, errKindUnknown
	}
	details, err := b.details()
	if err != nil {
		return model.ManualDevice{}, err
	}
	return model.ManualDevice{MAC: mac, IP: ip, IP6: ip6, Hostname: hostname, Label: label, Notes: notes, Kind: kind, Details: details}, nil
}

type editBody struct {
	Label         *string              `json:"label"`
	Notes         *string              `json:"notes"`
	Kind          *string              `json:"kind"`
	Trusted       *bool                `json:"trusted"`
	GroupID       *int64               `json:"groupId"`
	Owner         *string              `json:"owner"`
	Location      *string              `json:"location"`
	Serial        *string              `json:"serial"`
	WarrantyUntil *string              `json:"warrantyUntil"`
	Tags          *[]string            `json:"tags"`
	Fields        *[]model.DeviceField `json:"fields"`
	Version       int64                `json:"version"`
}

// deviceEdit validates the body of PATCH /api/devices/{id}.
func (b editBody) deviceEdit() (model.DeviceEdit, error) {
	if b.Version < 1 {
		return model.DeviceEdit{}, errVersionNeeded
	}
	e := model.DeviceEdit{Version: b.Version}
	if b.Label != nil {
		l := cleanLabel(*b.Label)
		if err := validLabel(l); err != nil {
			return model.DeviceEdit{}, err
		}
		e.Label = &l
	}
	if b.Notes != nil {
		n := cleanNotes(*b.Notes)
		if err := validNotes(n); err != nil {
			return model.DeviceEdit{}, err
		}
		e.Notes = &n
	}
	if b.Kind != nil {
		k := model.DeviceKind(*b.Kind)
		if k == "" || !validKind(k) {
			return model.DeviceEdit{}, errKindUnknown
		}
		e.Kind = &k
	}
	if b.Owner != nil {
		v, err := model.CheckOwner(*b.Owner)
		if err != nil {
			return model.DeviceEdit{}, err
		}
		e.Owner = &v
	}
	if b.Location != nil {
		v, err := model.CheckLocation(*b.Location)
		if err != nil {
			return model.DeviceEdit{}, err
		}
		e.Location = &v
	}
	if b.Serial != nil {
		v, err := model.CheckSerial(*b.Serial)
		if err != nil {
			return model.DeviceEdit{}, err
		}
		e.Serial = &v
	}
	if b.WarrantyUntil != nil {
		v, err := model.CheckWarranty(*b.WarrantyUntil)
		if err != nil {
			return model.DeviceEdit{}, err
		}
		e.WarrantyUntil = &v
	}
	if b.Tags != nil {
		v, err := model.CheckTags(*b.Tags)
		if err != nil {
			return model.DeviceEdit{}, err
		}
		e.Tags = &v
	}
	if b.Fields != nil {
		v, err := model.CheckFields(*b.Fields)
		if err != nil {
			return model.DeviceEdit{}, err
		}
		e.Fields = &v
	}
	e.Trusted = b.Trusted
	if b.GroupID != nil {
		if *b.GroupID < 0 {
			return model.DeviceEdit{}, errors.New("groupId must be 0 or a group id")
		}
		e.GroupID = b.GroupID
	}
	return e, nil
}

type linkBody struct {
	ADeviceID int64  `json:"aDeviceId"`
	APort     string `json:"aPort"`
	BDeviceID int64  `json:"bDeviceId"`
	BPort     string `json:"bPort"`
}

// linkPatch is the body of PATCH /api/links/{id}. Only the ports change; the devices are
// accepted so that a request that names other ones is refused and not ignored.
type linkPatch struct {
	ADeviceID *int64  `json:"aDeviceId"`
	BDeviceID *int64  `json:"bDeviceId"`
	APort     *string `json:"aPort"`
	BPort     *string `json:"bPort"`
}

// ports cleans the ports that are given and checks their length.
func (p linkPatch) ports() (aPort, bPort *string, err error) {
	for _, in := range []struct {
		src *string
		dst **string
	}{{p.APort, &aPort}, {p.BPort, &bPort}} {
		if in.src == nil {
			continue
		}
		v := cleanLabel(*in.src)
		if utf8.RuneCountInString(v) > maxPortRunes {
			return nil, nil, errPortLong
		}
		*in.dst = &v
	}
	return aPort, bPort, nil
}

// manualLink validates the body of POST /api/links. That both devices exist is the store's concern.
func (b linkBody) manualLink() (model.ManualLink, error) {
	if b.ADeviceID == b.BDeviceID {
		return model.ManualLink{}, errSelfLink
	}
	aPort, bPort := cleanLabel(b.APort), cleanLabel(b.BPort)
	if utf8.RuneCountInString(aPort) > maxPortRunes || utf8.RuneCountInString(bPort) > maxPortRunes {
		return model.ManualLink{}, errPortLong
	}
	return model.ManualLink{ADeviceID: b.ADeviceID, APort: aPort, BDeviceID: b.BDeviceID, BPort: bPort}, nil
}
