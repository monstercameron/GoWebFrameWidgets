//go:build !production

package ds

// Dev reports whether this is a development build. Guard checks that only feed
// Warn with it, so production builds leave them out.
const Dev = true
