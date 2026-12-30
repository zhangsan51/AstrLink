package agentskills

// ValidApproval checks the user's preference for one installed skill. The server
// independently enforces the grant and the one-use permission options.
func ValidApproval(policy string) bool {
	return policy == "" || policy == "ask" || policy == "caller" || policy == "manual"
}
