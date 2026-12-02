package app

import (
	"path/filepath"

	"github.com/cionz0/hdsort/internal/domain"
)

// KeepForThisScan stores folder on the session. A new scan does not copy it.
func KeepForThisScan(session domain.Session, folder string) (domain.Session, error) {
	if session.Status() != domain.StatusOpen {
		return session, domain.ErrSessionNotOpen
	}
	folder = filepath.Clean(folder)
	if folder == "" || folder == "." {
		return session, domain.ErrEmptyPath
	}
	next := session
	next.Originals = append([]string(nil), session.Originals...)
	for _, path := range next.Originals {
		if filepath.Clean(path) == folder {
			return next, nil
		}
	}
	next.Originals = append(next.Originals, folder)
	return next, nil
}

// DropScanOriginal removes folder from the session mark. It does not change the library.
func DropScanOriginal(session domain.Session, folder string) (domain.Session, error) {
	if session.Status() != domain.StatusOpen {
		return session, domain.ErrSessionNotOpen
	}
	folder = filepath.Clean(folder)
	next := session
	next.Originals = nil
	for _, path := range session.Originals {
		if filepath.Clean(path) == folder {
			continue
		}
		next.Originals = append(next.Originals, path)
	}
	return next, nil
}

// ProtectOriginals applies kept folders after DefaultKeeper. A path inside a
// kept folder is not a delete suggestion. When every member is inside one,
// the group has no delete suggestion.
func ProtectOriginals(groups []domain.ExactGroup, folders []string) ([]domain.ExactGroup, error) {
	out := make([]domain.ExactGroup, len(groups))
	for i, group := range groups {
		next, err := protectGroup(group, folders)
		if err != nil {
			return nil, err
		}
		out[i] = next
	}
	return out, nil
}

func protectGroup(group domain.ExactGroup, folders []string) (domain.ExactGroup, error) {
	members := group.Members()
	var inside []domain.FileRef
	var outside []domain.FileRef
	for _, member := range members {
		if insideAny(folders, member.Path) {
			inside = append(inside, member)
			continue
		}
		outside = append(outside, member)
	}
	if len(inside) == 0 {
		return group, nil
	}
	if len(outside) == 0 {
		return group.WithoutRecommendation(), nil
	}
	rec, ok := group.Recommendation()
	keeper := inside[0].Path
	reason := domain.ReasonPlainName
	text := ""
	if ok {
		reason = rec.Reason
		text = rec.Text
		if insideAny(folders, rec.Keeper) {
			keeper = rec.Keeper
		}
	}
	trash := make([]string, len(outside))
	for i, member := range outside {
		trash[i] = member.Path
	}
	next, err := domain.NewRecommendation(keeper, trash, reason)
	if err != nil {
		return domain.ExactGroup{}, err
	}
	next.Text = text
	return group.WithRecommendation(next)
}

func insideAny(folders []string, path string) bool {
	for _, folder := range folders {
		if folder == "" {
			continue
		}
		if domain.PathInside(folder, path) {
			return true
		}
	}
	return false
}

func keptFolders(session domain.Session, lib LibraryRepository) ([]string, error) {
	remembered, err := lib.Originals()
	if err != nil {
		return nil, err
	}
	return append(append([]string(nil), remembered...), session.Originals...), nil
}
