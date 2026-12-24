// Package simulator は、必須要件を変えたときに対象となる過去の応募者を集計する。
// 保存済みの判定だけを使い、AIは呼び出さない。
package simulator

const (
	Met     = "met"
	Unmet   = "unmet"
	Unknown = "unknown"

	Matched    = "matched"
	NeedsCheck = "needs_check"
	Excluded   = "excluded"
)

type Item struct {
	RequirementID int64  `json:"requirementId"`
	Verdict       string `json:"verdict"`
	Evidence      string `json:"evidence"`
}

// Candidate は試算の対象となる過去の応募者。Last で始まる項目は前回の選考結果を表す。
type Candidate struct {
	ID            int64  `json:"candidateId"`
	Name          string `json:"name"`
	LastJobTitle  string `json:"lastJobTitle"`
	LastDecidedOn string `json:"lastDecidedOn"`
	LastReason    string `json:"lastReason"`
	Model         string `json:"model"` // 判定に使ったモデル
	Items         []Item `json:"items"`
}

type Requirement struct {
	ID   int64
	Must bool // 求人に保存されている値
}

type Count struct {
	Matched    int `json:"matched"`
	NeedsCheck int `json:"needsCheck"`
	Excluded   int `json:"excluded"`
}

// RequirementEffect の MatchedIfRelaxed は、その要件だけを歓迎に変えた場合の対象人数。
// 歓迎要件と、最後の1件の必須要件では nil となる。
type RequirementEffect struct {
	RequirementID    int64 `json:"requirementId"`
	Must             bool  `json:"must"`
	MatchedIfRelaxed *int  `json:"matchedIfRelaxed"`
	Largest          bool  `json:"largest"`
}

type ResultCandidate struct {
	Candidate
	Category string `json:"category"`
	IsNew    bool   `json:"isNew"` // 保存されている要件では対象ではなかった
}

type Result struct {
	Current      Count               `json:"current"` // 保存されている要件での人数
	Simulated    Count               `json:"simulated"`
	Unevaluated  []Candidate         `json:"unevaluated"` // 判定がそろっておらず、人数に含めない人
	Requirements []RequirementEffect `json:"requirements"`
	Candidates   []ResultCandidate   `json:"candidates"`
}

// Run は must に含まれる要件を必須として試算する。
func Run(reqs []Requirement, must map[int64]bool, pool []Candidate) Result {
	res := Result{Unevaluated: []Candidate{}, Requirements: []RequirementEffect{}, Candidates: []ResultCandidate{}}
	saved := map[int64]bool{}
	for _, r := range reqs {
		if r.Must {
			saved[r.ID] = true
		}
	}

	var evaluated []Candidate
	for _, c := range pool {
		if hasAllItems(c, reqs) {
			evaluated = append(evaluated, c)
		} else {
			res.Unevaluated = append(res.Unevaluated, c)
		}
	}
	res.Current = count(evaluated, saved)
	res.Simulated = count(evaluated, must)

	best := 0
	for _, r := range reqs {
		e := RequirementEffect{RequirementID: r.ID, Must: must[r.ID]}
		if e.Must && len(must) > 1 {
			n := count(evaluated, without(must, r.ID)).Matched
			e.MatchedIfRelaxed = &n
			best = max(best, n-res.Simulated.Matched)
		}
		res.Requirements = append(res.Requirements, e)
	}
	for i := range res.Requirements {
		n := res.Requirements[i].MatchedIfRelaxed
		res.Requirements[i].Largest = best > 0 && n != nil && *n-res.Simulated.Matched == best
	}

	for _, want := range []string{Matched, NeedsCheck} {
		for _, c := range evaluated {
			if categorize(c, must) == want {
				res.Candidates = append(res.Candidates, ResultCandidate{
					Candidate: c, Category: want, IsNew: want == Matched && categorize(c, saved) != Matched,
				})
			}
		}
	}
	return res
}

func categorize(c Candidate, must map[int64]bool) string {
	category := Matched
	for _, it := range c.Items {
		if !must[it.RequirementID] {
			continue
		}
		switch it.Verdict {
		case Met:
		case Unmet:
			return Excluded
		default:
			category = NeedsCheck
		}
	}
	return category
}

func count(cs []Candidate, must map[int64]bool) Count {
	var n Count
	for _, c := range cs {
		switch categorize(c, must) {
		case Matched:
			n.Matched++
		case NeedsCheck:
			n.NeedsCheck++
		default:
			n.Excluded++
		}
	}
	return n
}

func hasAllItems(c Candidate, reqs []Requirement) bool {
	found := map[int64]bool{}
	for _, it := range c.Items {
		found[it.RequirementID] = true
	}
	for _, r := range reqs {
		if !found[r.ID] {
			return false
		}
	}
	return true
}

func without(must map[int64]bool, id int64) map[int64]bool {
	m := make(map[int64]bool, len(must))
	for k := range must {
		if k != id {
			m[k] = true
		}
	}
	return m
}
