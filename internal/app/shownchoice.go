package app

import "github.com/cionz0/hdsort/internal/domain"

// RecordShownChoices stores the choice a radio is showing when no decision
// exists yet. A recommendation's keeper becomes keep, and each path in its
// delete list becomes delete. A decision already stored for that path stays.
// A group with no recommendation is left untouched, as is every similar group.
func RecordShownChoices(session domain.Session) (domain.Session, error) {
	if session.Status() != domain.StatusOpen {
		return session, domain.ErrSessionNotOpen
	}
	next := session
	for _, group := range session.Exact {
		rec, ok := group.Recommendation()
		if !ok {
			continue
		}
		var err error
		next, err = recordIfUnset(next, rec.Keeper, domain.ChoiceKeep)
		if err != nil {
			return session, err
		}
		for _, path := range rec.Trash {
			next, err = recordIfUnset(next, path, domain.ChoiceDelete)
			if err != nil {
				return session, err
			}
		}
	}
	return next, nil
}

func recordIfUnset(session domain.Session, path string, choice domain.Choice) (domain.Session, error) {
	if _, ok := choiceFor(session.Decisions, path); ok {
		return session, nil
	}
	return domain.RecordDecision(session, path, choice)
}
