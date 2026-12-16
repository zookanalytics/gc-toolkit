package listing

import "github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"

// Offers answers, for each live bead that carries a recommendation, what Accept
// does with it now ([recommendation.Read] and [recommendation.Snapshot.Offer]),
// the rule `gctk bead accept` reads live and prints with --dry-run, in one read
// over the listing's rows. A bead whose recommendation could not be read gets no
// offer, as Accept would refuse it. A read of the store that fails returns its
// error.
func (ls *Listing) Offers() (map[string]recommendation.Offer, error) {
	var carrying []string
	for _, r := range ls.live {
		if rec, err := recommendation.Of(r); err == nil && rec != nil {
			carrying = append(carrying, r.ID)
		}
	}
	offers := map[string]recommendation.Offer{}
	if len(carrying) == 0 {
		return offers, nil
	}
	snap, err := recommendation.Read(ls.pass, carrying...)
	if err != nil {
		return nil, err
	}
	for _, id := range carrying {
		if o, err := snap.Offer(id); err == nil {
			offers[id] = o
		}
	}
	return offers, nil
}
