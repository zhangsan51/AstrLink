//go:build !darwin && !windows

package agents

func opensLinks(string) bool { return false }
