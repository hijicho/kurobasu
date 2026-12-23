// Package tags defines the tags visitors can attach to an offering from the
// course detail page (「この授業にタグ付けする」).
//
// To add, remove or rename a tag, edit All below — nothing else needs to
// change. The frontend reads the list from the API, so it follows
// automatically.
//
//   - Key is what's stored in offering_tag_votes.tag_key. Keep it stable:
//     changing a Key starts that tag's count over from zero.
//   - Label is what's shown on screen. It can be changed freely; existing
//     votes keep counting because they're stored by Key.
//   - Removing a tag hides it (and its votes) from the page, but leaves the
//     votes in the database, so adding the same Key back restores its count.
//   - The order here is the display order among tags with the same count.
package tags

// Tag is one selectable tag.
type Tag struct {
	Key   string
	Label string
}

// All is the list of tags currently offered.
var All = []Tag{
	{Key: "attendance_required", Label: "出席必須"},
	{Key: "study_before_exam", Label: "試験前頑張れ"},
	{Key: "absence_limit", Label: "欠席上限あり"},
	{Key: "textbook_required", Label: "教科書必須"},
}

// IsValid reports whether key is one of the tags in All.
func IsValid(key string) bool {
	for _, t := range All {
		if t.Key == key {
			return true
		}
	}
	return false
}
