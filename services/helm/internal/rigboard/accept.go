package rigboard

import "github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"

// offerAccept puts on each open question's row the recommendation that names
// it, when Accept takes that recommendation now, by the recommendation
// domain's answer for the bead the question holds (gathered.offers). The board
// decides neither whether Accept takes it nor what a yes to it lets go on. A
// question can hold the bead of one such recommendation at most, since Accept
// takes none whose question holds another open bead.
func (bt *built) offerAccept() {
	for bead, o := range bt.ix.g.offers {
		if !o.Takes || o.Question != recommendation.QuestionOpen || o.Recommendation == nil {
			continue
		}
		rec := o.Recommendation
		r, ok := bt.rows[rec.Gate]
		if !ok || r.Ask != AskQuestion {
			continue
		}
		r.Accept = &Accept{Bead: bead, Sentence: rec.Sentence, Formula: rec.Formula, LetsGoOn: o.LetsGoOn}
		bt.rows[rec.Gate] = r
	}
}
