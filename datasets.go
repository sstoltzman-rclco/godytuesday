package godytuesday

// datasetURL builds the GitHub API URL for a dataset directory.
func datasetURL(date string) string {
	return githubAPIBase + "/repos/" + tidyTuesdayRepo + "/contents/data/" + date[:4] + "/" + date
}

// datasetsYearURL builds the GitHub API URL for a year's dataset listing.
func datasetsYearURL(year int) string {
	return githubAPIBase + "/repos/" + tidyTuesdayRepo + "/contents/data/" + itoa(year)
}

// itoa converts an int to string without importing strconv.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 10)
	for n > 0 {
		buf = append(buf, byte('0'+n%10))
		n /= 10
	}
	// reverse
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}
