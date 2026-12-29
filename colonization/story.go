package colonization

// Story is a projection of a synthetic scenario ledger, not a prediction.
// EvidenceIndexes index Result.Events from zero; events are references, not
// automatically causal links. Status distinguishes witnessed patterns from
// cases whose event record cannot support the requested interpretation.
type Story struct {
	ScenarioID      string   `json:"scenario_id"`
	Pattern         string   `json:"pattern"`
	Status          string   `json:"status"`
	Summary         string   `json:"summary"`
	EvidenceIndexes []int    `json:"evidence_indexes"`
	Limitations     []string `json:"limitations"`
}

const (
	syntheticLimit = "Synthetic food-only scenario; no calibrated ecology, physiology, or real settlement prediction."
	temporalLimit = "Sequence establishes temporal association only; recovery mechanism is not demonstrated by the ledger."
)

// Sift extracts bounded narrative patterns from the dated ledger. A recovery
// episode containing a delivery or production event may be interesting, but
// that coincidence alone does not demonstrate that either caused recovery.
// An absent event is not evidence that the underlying phenomenon is impossible.
func Sift(r Result) []Story {
	out := make([]Story, 0)
	story := func(pattern, status, summary string, indexes []int, limits ...string) {
		out = append(out, Story{
			ScenarioID: r.ScenarioID,
			Pattern: pattern, Status: status,
			Summary: summary, EvidenceIndexes: indexes,
			Limitations: append([]string{syntheticLimit}, limits...),
		})
	}

	if len(r.Events) == 0 {
		story("insufficient-ledger", "UNKNOWN", "No events supplied; no chronological pattern established.", []int{})
		return out
	}
	// Reject inversions instead of sorting: sorting could invent the sequence
	// required for a pattern match and would obscure the original event index.
	for i, e := range r.Events {
		if e.Day < 0 || (i > 0 && e.Day < r.Events[i-1].Day) {
			story("invalid-chronology", "UNKNOWN", "Ledger dates are invalid or out of order.", []int{i})
			return out
		}
	}

	decline := -1
	stockout := -1
	totalShortage := false
	observedDelivery := false
	for i, e := range r.Events {
		switch e.Type {
		case "STOCKOUT":
			if e.Quantity > 0 {
				stockout = i
				totalShortage = true
			}
		case "DECLINE":
			if decline >= 0 {
				story("unresolved-decline-sequence", "UNKNOWN", "Repeated decline without an intervening recovery.", []int{decline, i})
			} else {
				decline = i
			}
		case "SHIP_ARRIVE":
			if e.Quantity > 0 {
				observedDelivery = true
			}
		case "RECOVER":
			if decline < 0 {
				story("unmatched-recovery", "UNKNOWN", "Recovery recorded without an earlier matched decline.", []int{i})
				continue
			}
			indexes := []int{decline}
			summary := "A recorded decline was followed by recovery."
			delivery, production := false, false
			// Include only events within the decline-to-recovery interval.
			// A delivery after recovery or before decline is not a rescue witness.
			for j := decline + 1; j < i; j++ {
				in := r.Events[j]
				if in.Quantity <= 0 {
					continue
				}
				if in.Type == "SHIP_ARRIVE" {
					delivery = true
					indexes = append(indexes, j)
				} else if in.Type == "PRODUCE" {
					production = true
					indexes = append(indexes, j)
				}
			}
			if delivery && production {
				summary += " Delivery and production occurred during the episode."
			} else if delivery {
				summary += " Delivery occurred during the episode."
			} else if production {
				summary += " Production occurred during the episode."
			}
			indexes = append(indexes, i)
			story("decline-recovery", "OBSERVED_IN_SYNTHETIC_LEDGER", summary, indexes, temporalLimit)
			decline = -1
		}
	}
	if decline >= 0 {
		indexes := []int{decline}
		if stockout > decline {
			indexes = append(indexes, stockout)
		}
		story("unresolved-decline", "OBSERVED_IN_SYNTHETIC_LEDGER", "Decline is recorded without a later recovery in the supplied ledger.", indexes,
			"The finite observation horizon cannot establish permanent failure or abandonment.")
	}
	if len(out) == 0 {
		// Ledger horizon only. Avoid interpreting absence of stockout as
		// self-sufficiency, and do not assume a shipment is a rescue.
		switch {
		case totalShortage:
			story("shortage", "OBSERVED_IN_SYNTHETIC_LEDGER", "A shortage was recorded without a matched decline/recovery episode.", []int{stockout})
		case observedDelivery:
			indexes := make([]int, 0)
			for i, e := range r.Events {
				if e.Type == "SHIP_ARRIVE" && e.Quantity > 0 { indexes = append(indexes, i) }
			}
			story("delivery-observed", "OBSERVED_IN_SYNTHETIC_LEDGER", "One or more deliveries were recorded; no decline/recovery episode was established.", indexes,
				"Delivery alone is not evidence of rescue, long-term resilience, or self-sufficiency.")
		default:
			story("no-matched-pattern", "UNKNOWN", "No supported shortage, delivery, or decline/recovery pattern was found.", []int{})
		}
	}
	return out
}
