package render

import (
	"strings"
	"testing"

	"github.com/FlexEbat/Netscribe/internal/model"
)

func withDetails(src fakeSource) fakeSource {
	d := &src.topo.Devices[0]
	d.Owner = "Anna | IT"
	d.Location = "Rack 2"
	d.Serial = "SN-1"
	d.WarrantyUntil = "2030-05-31"
	d.Tags = []string{"core", "lobby"}
	d.Fields = []model.DeviceField{{Name: "VLAN", Value: "10"}, {Name: "Note", Value: "<b>x</b>"}}
	return src
}

func TestExportsPrintWhatAPersonWroteAboutADevice(t *testing.T) {
	src := withDetails(sample())

	md := string(export(t, src, FormatMarkdown).Body)
	for _, want := range []string{
		"## Device details", "| Device | Owner | Location | Serial | Warranty until | Tags | Fields |",
		`Anna \| IT`, "Rack 2", "SN-1", "2030-05-31", "core, lobby", "VLAN: 10; Note: &lt;b&gt;x&lt;/b&gt;",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("the Markdown lacks %q:\n%s", want, md)
		}
	}

	html := string(export(t, src, FormatHTML).Body)
	for _, want := range []string{
		"<h2>Device details</h2>", "<td>Anna | IT</td>", "<td>Rack 2</td>", "<td>2030-05-31</td>", "<td>core, lobby</td>",
		"VLAN: 10; Note: &lt;b&gt;x&lt;/b&gt;",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the HTML lacks %q", want)
		}
	}
	if strings.Contains(html, "<b>x</b>") {
		t.Error("a field value was not escaped in the HTML")
	}

	drawio := string(export(t, src, FormatDrawio).Body)
	if !strings.Contains(drawio, "Anna | IT") || !strings.Contains(drawio, "Rack 2") {
		t.Error("the draw.io label lacks the owner or the location")
	}
}

func TestExportsLeaveOutTheDetailsSectionWhenNoDeviceHasAny(t *testing.T) {
	src := sample()
	for _, f := range []string{FormatMarkdown, FormatHTML} {
		if body := string(export(t, src, f).Body); strings.Contains(body, "Device details") {
			t.Errorf("%s has a details section without any detail", f)
		}
	}
}
