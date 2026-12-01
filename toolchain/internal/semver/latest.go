package semver

// Latest returns the highest release tag in tags, preferring the last tag at a version.
func Latest(tags []string) (string, bool) {
	best := ""
	var bestVersion Version
	for _, tag := range tags {
		version, ok := Parse(tag)
		if !ok {
			continue
		}
		if best == "" || version.Compare(bestVersion) >= 0 {
			best, bestVersion = tag, version
		}
	}
	return best, best != ""
}
