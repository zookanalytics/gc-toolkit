package listing

import "github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"

// Offers answers, for each live bead that carries a recommendation, what Accept
// does with it now ([recommendation.Read] and [recommendation.Snapshot.Offer]),
// the rule `gctk bead accept` reads live and prints with --dry-run, in one read
// over the listing's rows. A bead whose recommendation could not be read gets no
// offer, as Accept would refuse it. A read of the store that fails returns its
// error. The listing's rows leave out what the store's listing leaves out, such
// as a pinned bead. So where a recommendation's question also holds a pinned
// bead, the offer here takes, while Accept's live read, which reads the
// question's dependents from the store, refuses it at the click and names that
// bead.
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
