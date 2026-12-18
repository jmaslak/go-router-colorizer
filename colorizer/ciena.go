// Copyright (C) 2021-2026 Joelle Maslak
// SPDX-License-Identifier: Artistic-2.0

package colorizer

import "strings"

// Column fragments for the tabular output of the Ciena CLI, where every row is
// bounded and separated by "|" characters:
//
//	| Admin State        | Enabled        |
//
// cell is one column body, index a leading row-number column.
const (
	cienaCell  = `([^|]+)`
	cienaIndex = `(\|\s+[0-9]*\s*\|)`
	cienaBar   = `(\|)`
	cienaMAC   = `[0-9a-fA-F]{2}(?::[0-9a-fA-F]{2}){5}`

	// "ntp show" row fragments: the four columns before Admin State, the
	// Oper State column between Admin State and Server State, the three
	// columns after Server State, and one unpadded, uncolorized cell value.
	cienaNTPHead = `^(\|[^|]*\|[^|]*\|[^|]*\|[^|]*\|)`
	cienaNTPMid  = `(\s*\|[^|]*\|)`
	cienaNTPTail = `(\s*\|[^|]*\|[^|]*\|\s*-?[0-9]+\.[0-9]+\|[^\n]*)$`
	cienaNTPWord = `([^|\s\x1b](?:[^|]*[^|\s])?)`
)

// cienaRules cover Ciena WDM and packet-optical devices.
var cienaRules = []rule{
	// Admin and operational state, as reported by several "show" commands.
	group(`^(\|\s?Admin State \s+\|)(\s?Enabled )([^\n]+)$`, "", green, ""),
	group(`^(\|\s?Admin State \s+\|)(\s?Disabled )([^\n]+)$`, "", orange, ""),
	group(`^(\|\s?Admin State \s+\|)`+cienaCell+`([^\n]+)$`, "", red, ""),

	group(`^(\|\s?Operational State \s+\|)(\s?Up           )([^\n]+)$`, "", green, ""),
	group(`^(\|\s?Operational State \s+\|)(\s?Initializing )([^\n]+)$`, "", orange, ""),
	group(`^(\|\s?Operational State \s+\|)`+cienaCell+`([^\n]+)$`, "", red, ""),

	// "Oper State" and the per-family operational states, as reported by
	// "interface show". The catch-all requires the cell to open with a space,
	// so it cannot match a cell the "Up" rule has already colorized.
	group(`^(\|\s?(?:Oper|IPv4 Operational|IPv6 Operational) State \s+\|)( Up )([^\n]+)$`, "", green, ""),
	group(`^(\|\s?(?:Oper|IPv4 Operational|IPv6 Operational) State \s+\|)( [^|]+)([^\n]+)$`, "", red, ""),

	// "interface port show": Name | Type | Admin State | Operational State |
	// MAC address | Speed | Duplex. The MAC address column identifies the
	// table. Each state column is colorized by its own pair of rules, which
	// stack because each rewrites only its own column; as above, each
	// catch-all requires the cell to open with a space.
	group(`^(\|[^|]+\|[^|]+\|)( Enabled )(\s*\|[^|]+\|\s*`+cienaMAC+`\s*\|[^\n]*)$`, "", green, ""),
	group(`^(\|[^|]+\|[^|]+\|)( [^|]+)(\|[^|]+\|\s*`+cienaMAC+`\s*\|[^\n]*)$`, "", red, ""),
	group(`^(\|[^|]+\|[^|]+\|[^|]+\|)( Up )(\s*\|\s*`+cienaMAC+`\s*\|[^\n]*)$`, "", green, ""),
	group(`^(\|[^|]+\|[^|]+\|[^|]+\|)( [^|]+)(\|\s*`+cienaMAC+`\s*\|[^\n]*)$`, "", red, ""),

	// "interface show", the INTERFACES MANAGEMENT table: Name | Admin State |
	// Oper State | Port. Only the exact state pairs below are colorized; a
	// row whose states are anything else is left alone.
	alternate(`^`+cienaBar+cienaCell+cienaBar+`( Enabled\s+)`+cienaBar+`( Up\s+)`+cienaBar+cienaCell+cienaBar+`$`, green),
	alternate(`^`+cienaBar+cienaCell+cienaBar+`( Enabled\s+)`+cienaBar+`( Down\s+)`+cienaBar+cienaCell+cienaBar+`$`, red),
	alternate(`^`+cienaBar+cienaCell+cienaBar+`( Disabled\s+)`+cienaBar+`( Down\s+)`+cienaBar+cienaCell+cienaBar+`$`, orange),

	// "ntp show": IP Address | Host Name | Auth | Config State | Admin State |
	// Oper State | Server State | Server Condition | Auth State | Offset (ms).
	// The column count and the numeric offset identify the table. An enabled
	// server is green when reachable and has its server state red otherwise;
	// a server that is not enabled has both states orange. These cells have
	// no leading space, so cienaNTPWord refuses a cell that opens with an
	// escape instead, which keeps the later rules off a colorized row.
	group(cienaNTPHead+`(Ena)`+cienaNTPMid+`(Reach)`+cienaNTPTail, "", green, "", green, ""),
	group(cienaNTPHead+`(Ena)`+cienaNTPMid+cienaNTPWord+cienaNTPTail, "", green, "", red, ""),
	group(cienaNTPHead+cienaNTPWord+cienaNTPMid+cienaNTPWord+cienaNTPTail, "", orange, "", orange, ""),

	// "xcvr show xcvr N/N".
	group(`^`+cienaBar+`( Tx Power \(dBm\)\s*)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)([^\n]+)$`,
		"", info, "", red, ""),
	group(`^`+cienaBar+`( Tx Power \(dBm\)\s*)`+cienaBar+`(\s+`+pLight+`\s+)([^\n]+)$`,
		"", info, "", info, ""),
	group(`^`+cienaBar+`( Rx Power \(dBm\)\s*)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)([^\n]+)$`,
		"", info, "", red, ""),
	group(`^`+cienaBar+`( Rx Power \(dBm\)\s*)`+cienaBar+`(\s+`+pLight+`\s+)([^\n]+)$`,
		"", info, "", info, ""),

	// "xcvr show xcvr status", which adds a port number column.
	group(`^`+cienaIndex+`( Tx Power \(dBm\)\s*)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)([^\n]+)$`,
		"", info, "", red, ""),
	group(`^`+cienaIndex+`( Tx Power \(dBm\)\s*)`+cienaBar+`(\s+`+pLight+`\s+)([^\n]+)$`,
		"", info, "", info, ""),
	group(`^`+cienaIndex+`( Rx Power \(dBm\)\s*)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)([^\n]+)$`,
		"", info, "", red, ""),
	group(`^`+cienaIndex+`( Rx Power \(dBm\)\s*)`+cienaBar+`(\s+`+pLight+`\s+)([^\n]+)$`,
		"", info, "", info, ""),

	// "ptp show ptp N/N [status]".
	group(`^(\|(?:\sTransmitter)? State \s+\|)( Enabled \s+)`+cienaBar+`( Up | Enabled )([^\n]+)$`,
		"", green, "", green, ""),
	group(`^(\|(?:\sTransmitter)? State \s+\|)( Enabled \s+)`+cienaBar+cienaCell+`([^\n]+)$`,
		"", green, "", red, ""),
	group(`^(\|(?:\sTransmitter)? State \s+\|)( Disabled \s+)`+cienaBar+cienaCell+`([^\n]+)$`,
		"", orange, "", orange, ""),

	// Amplifier and channel power, reported as a pair of readings.
	group(`^`+cienaIndex+`( Actual Power \(dBm\)\s*)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)([^\n]+)$`,
		"", info, "", red, "", red, ""),
	group(`^`+cienaIndex+`( Actual Power \(dBm\)\s*)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)`+cienaBar+`(\s+`+pLight+`\s+)([^\n]+)$`,
		"", info, "", red, "", info, ""),
	group(`^`+cienaIndex+`( Actual Power \(dBm\)\s*)`+cienaBar+`(\s+`+pLight+`\s+)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)([^\n]+)$`,
		"", info, "", info, "", red, ""),
	group(`^`+cienaIndex+`( Actual Power \(dBm\)\s*)`+cienaBar+`(\s+`+pLight+`\s+)`+cienaBar+`(\s+`+pLight+`\s+)([^\n]+)$`,
		"", info, "", info, "", info, ""),

	group(`^`+cienaIndex+`( Actual Aggregate Power \(dBm\)\s*)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)([^\n]+)$`,
		"", info, "", red, "", red, ""),
	group(`^`+cienaIndex+`( Actual Aggregate Power \(dBm\)\s*)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)`+cienaBar+`(\s+`+pLight+`\s+)([^\n]+)$`,
		"", info, "", red, "", info, ""),
	group(`^`+cienaIndex+`( Actual Aggregate Power \(dBm\)\s*)`+cienaBar+`(\s+`+pLight+`\s+)`+cienaBar+`(\s+`+pVeryLowLight+`\s+)([^\n]+)$`,
		"", info, "", info, "", red, ""),
	group(`^`+cienaIndex+`( Actual Aggregate Power \(dBm\)\s*)`+cienaBar+`(\s+`+pLight+`\s+)`+cienaBar+`(\s+`+pLight+`\s+)([^\n]+)$`,
		"", info, "", info, "", info, ""),

	alternate(`^`+cienaIndex+`( Span Loss \(dB\)\s*)`+cienaBar+`(\s+`+pNum+`\s+)`+cienaBar+`(\s+`+pNum+`\s+)`+cienaBar+`$`, info),

	// Optical return loss: more loss is better, so the thresholds run the
	// opposite way from the power readings above.
	group(`^(\|\s+\|)( Optical Return Loss \(dB\))(\s+\|\s+)(`+pGoodReturnLoss+`)(\s+\|)$`,
		"", green, "", green, ""),
	group(`^(\|\s+\|)( Optical Return Loss \(dB\))(\s+\|\s+)(`+pWarnReturnLoss+`)(\s+\|)$`,
		"", orange, "", orange, ""),
	group(`^(\|\s+\|)( Optical Return Loss \(dB\))(\s+\|\s+)(`+pBadReturnLoss+`)(\s+\|)$`,
		"", red, "", red, ""),

	// "alarm show". An alarm whose description is one of the overrides is
	// downgraded to a warning: those are routine on a link whose far end is
	// down, and are already reported by the interface rules.
	alternate(`^`+cienaBar+`(\s*[0-9]*)`+cienaBar+`(\s+)`+cienaBar+cienaCell+cienaBar+`(\s+[0-9]+)`+
		cienaBar+`(`+cienaSeverity+`)`+cienaBar+cienaCell+cienaBar+cienaCell+
		cienaBar+`(\s+`+pBigOverrides+`\s+)`+cienaBar+`$`, orange),
	alternate(`^`+cienaBar+`(\s*[0-9]*)`+cienaBar+`(\s+)`+cienaBar+cienaCell+cienaBar+`(\s+[0-9]+)`+
		cienaBar+`(`+cienaSeverity+`)`+cienaBar+cienaCell+cienaBar+cienaCell+
		cienaBar+cienaCell+cienaBar+`$`, red),
	// Acknowledged alarms ("Y" in the second column) are less urgent.
	alternate(`^`+cienaBar+`(\s+[0-9]*)`+cienaBar+`(\s+Y\s*)`+cienaBar+cienaCell+cienaBar+`(\s+[0-9]+)`+
		cienaBar+`(\s*`+pBigAlarms+`\s*)`+cienaBar+cienaCell+cienaBar+cienaCell+
		cienaBar+cienaCell+cienaBar+`$`, orange),
	alternate(`^`+cienaBar+`(\s+[0-9]*)`+cienaBar+`(\s+Y\s*)`+cienaBar+cienaCell+cienaBar+`(\s+[0-9]+)`+
		cienaBar+`(\s*`+pLittleAlarms+`\s*)`+cienaBar+cienaCell+cienaBar+cienaCell+
		cienaBar+cienaCell+cienaBar+`$`, info),

	whole(`^(SHELL \S+ FAILURE[^\n]+)$`, red),

	// "ptp show". The older firmware reports five admin and five
	// operational columns; newer firmware adds a "Bit/Baud/Type/Const"
	// column to each half. Both layouts share the same rules: green when
	// enabled and up, red when enabled and anything else, orange when
	// disabled. These rows are wider than the terminal, so the pattern is
	// not anchored at the end of the line.
	alternate(cienaPTPRow(`( Ena )`, `(\s?Up\s+)`, 5), green),
	alternate(cienaPTPRow(`( Ena )`, cienaCell, 5), red),
	alternate(cienaPTPRow(`( Dis )`, cienaCell, 5), orange),
	alternate(cienaPTPRow(`( Ena )`, `(\s?Up\s+)`, 4), green),
	alternate(cienaPTPRow(`( Ena )`, cienaCell, 4), red),
	alternate(cienaPTPRow(`( Dis )`, cienaCell, 4), orange),

	// "module show".
	alternate(`^`+cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+`( Enabled \s+)`+cienaBar+cienaCell+
		cienaBar+`( Up \s+)`+cienaBar+cienaCell+cienaBar+`$`, green),
	alternate(`^`+cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+`( Enabled \s+)`+cienaBar+cienaCell+
		cienaBar+`( Initializing \s+)`+cienaBar+cienaCell+cienaBar+`$`, orange),
	alternate(`^`+cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+`( Enabled \s+)`+cienaBar+cienaCell+
		cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+`$`, red),
	alternate(`^`+cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+`( Disabled \s+)`+cienaBar+cienaCell+
		cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+`$`, orange),

	// "chassis power show".
	alternate(`^`+cienaBar+cienaCell+cienaBar+`(\s+Disabled\s+)`+cienaBar+cienaCell+cienaBar+cienaCell+
		cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+`$`, orange),
	alternate(`^`+cienaBar+cienaCell+cienaBar+`(\s+Enabled\s+)`+cienaBar+`(\s+Up\s+)`+cienaBar+cienaCell+
		cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+`$`, green),
	alternate(`^`+cienaBar+cienaCell+cienaBar+`(\s+Enabled\s+)`+cienaBar+`(\s+Faulted\s+)`+cienaBar+cienaCell+
		cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+cienaCell+cienaBar+`$`, red),

	whole(`^(Success! Preparing state dump\.\.\.\s*)$`, green),

	// Session and operator warnings. These are not anchored at the end of
	// the line because the device pads them.
	whole(`^(Terminal will be disconnected in 1 minute if it remains inactive\.)`, red),
	whole(`^(WARNING:)`, orange),
	whole(`^(  You cannot abort the restart operation once it has started\.)$`, orange),

	// Refusing an operation because a prerequisite is still enabled.
	whole(`^(ERROR: .*disabled)$`, red),
}

// cienaPTPRow matches a "ptp show" row: the PTP column, the admin state
// cell admin, cols more admin columns, the operational state cell oper, and
// cols more operational columns. Every column is its own submatch, between
// the submatches for the bars around it, as alternate expects.
func cienaPTPRow(admin, oper string, cols int) string {
	rest := strings.Repeat(cienaBar+cienaCell, cols)
	return `^` + cienaBar + cienaCell + cienaBar + admin + rest + cienaBar + oper + rest + cienaBar
}

// cienaSeverity matches the severity column of "alarm show", padded however
// the device chose to pad it.
const cienaSeverity = `\s*(?:` + pBigAlarms + `|` + pLittleAlarms + `)\s*`
