// Package model defines shared types and constants for gopriv.
package model

// AuthMethod describes how git should authenticate to private repositories.
type AuthMethod string

const (
	// MethodSSH forces git to use SSH for private repositories.
	MethodSSH AuthMethod = "ssh"
	// MethodHTTPS forces git to use HTTPS for private repositories.
	MethodHTTPS AuthMethod = "https"
)

// RunOptions holds parsed CLI flags for a gopriv run.
type RunOptions struct {
	UseSSH   bool
	UseHTTPS bool
	Save     bool
	ShowCfg  bool
	SSHKey   string
	Debug    bool
}

const (
	// FlagSSHShort is the short version of the SSH flag.
	FlagSSHShort = "s"
	// FlagSSHLong is the long version of the SSH flag.
	FlagSSHLong = "ssh"
	// FlagHTTPShort is the short version of the HTTPS flag.
	FlagHTTPShort = "H"
	// FlagHTTPLong is the long version of the HTTPS flag.
	FlagHTTPLong = "https"
	// FlagSaveShort is the short version of the save flag.
	FlagSaveShort = "S"
	// FlagSaveLong is the long version of the save flag.
	FlagSaveLong = "save"
	// FlagConfigShort is the short version of the config flag.
	FlagConfigShort = "c"
	// FlagConfigLong is the long version of the config flag.
	FlagConfigLong = "config"
	// FlagDebugShort is the short version of the debug flag.
	FlagDebugShort = "d"
	// FlagDebugLong is the long version of the debug flag.
	FlagDebugLong = "debug"
	// FlagSSHKeyShort is the short version of the SSH key flag.
	FlagSSHKeyShort = "i"
	// FlagSSHKeyLong is the long version of the SSH key flag.
	FlagSSHKeyLong = "ssh-key"
)
