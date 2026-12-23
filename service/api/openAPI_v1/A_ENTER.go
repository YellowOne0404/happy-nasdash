package openAPI_v1

import "happy-nasdash/api/openAPI_v1/panel"

type OpenApiGroup struct {
	PanelApiGroup panel.PanelApiGroup
}

var OpenApiGroupApp = new(OpenApiGroup)
