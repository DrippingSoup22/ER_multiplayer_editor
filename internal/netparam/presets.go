package netparam

// Presets lists each view's three presets. A nil Values map is the view's
// shipped defaults.
var Presets = map[View][]Preset{
	Invader: {
		{Name: "Vanilla", Values: nil}, // the view's shipped defaults
		{Name: "Fast", Values: map[string]float64{"maxBreakInTargetListCount": 12, "breakInRequestIntervalTimeSec": 12, "breakInRequestTimeOutSec": 10, "breakInRequestAreaCount": 12}},
		{Name: "Aggressive", Values: map[string]float64{"maxBreakInTargetListCount": 20, "breakInRequestIntervalTimeSec": 7, "breakInRequestTimeOutSec": 7, "breakInRequestAreaCount": 15}},
	},
	FindSigns: {
		{Name: "Vanilla", Values: nil}, // the view's shipped defaults
		{Name: "Fast", Values: map[string]float64{"reloadSignIntervalTime2": 20, "reloadSignTotalCount": 20, "reloadSignCellCount": 15, "singGetMax": 64, "signDownloadSpan": 15}},
		{Name: "Aggressive", Values: map[string]float64{"reloadSignIntervalTime2": 15, "reloadSignTotalCount": 20, "reloadSignCellCount": 20, "singGetMax": 64, "signDownloadSpan": 15}},
	},
	PlaceSign: {
		{Name: "Vanilla", Values: nil}, // the view's shipped defaults
		{Name: "Fast", Values: map[string]float64{"updateSignIntervalTime": 15, "signUpdateSpan": 20}},
		{Name: "Aggressive", Values: map[string]float64{"updateSignIntervalTime": 10, "signUpdateSpan": 10}},
	},
	Hunter: {
		{Name: "Vanilla", Values: nil}, // the view's shipped defaults
		{Name: "Fast", Values: map[string]float64{"reloadVisitListCoolTime": 10, "maxVisitListCount": 8, "reloadSearchCoopBlueMin": 12, "reloadSearchCoopBlueMax": 72, "allAreaSearchRateCoopBlue": 30}},
		{Name: "Aggressive", Values: map[string]float64{"reloadVisitListCoolTime": 6, "maxVisitListCount": 12, "reloadSearchCoopBlueMin": 8, "reloadSearchCoopBlueMax": 48, "allAreaSearchRateCoopBlue": 30}},
	},
}
