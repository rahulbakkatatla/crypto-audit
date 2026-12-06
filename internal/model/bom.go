package model

import "time"

// Risk levels reflect post-quantum migration urgency, not generic severity.
type Risk string

const (
	RiskCritical Risk = "CRITICAL" // broken today (MD5/DES) or harvest-now-decrypt-later exposure
	RiskHigh     Risk = "HIGH"     // quantum-vulnerable asymmetric crypto (RSA/ECC/DH)
	RiskMedium   Risk = "MEDIUM"   // weak or misuse-prone (SHA-1, static IV, ECB)
	RiskLow      Risk = "LOW"      // quantum-safe today (AES-256, ML-DSA, ML-KEM)
	RiskInfo     Risk = "INFO"     // informational - config refs, keystore files, unknown
)

type Kind string

const (
	KindAPICall     Kind = "api_call"      // e.g. Cipher.getInstance("RSA")
	KindDependency  Kind = "dependency"    // crypto lib in build files
	KindConfigKey   Kind = "config_key"    // key/cert/secret reference in config
	KindKeyStore    Kind = "keystore_file" // .jks/.p12/.pem etc on disk
	KindProtocol    Kind = "protocol"      // TLS/SSL version strings
	KindKeyMaterial Kind = "key_material"  // inline PEM blocks, hardcoded keys
)

type Finding struct {
	File        string `json:"file"`
	Line        int    `json:"line"`
	Container   string `json:"container,omitempty"` // enclosing method/function (AST-lite)
	Context     string `json:"context,omitempty"`   // source|test|fixture|example|docs|generated
	Kind        Kind   `json:"kind"`
	Algorithm   string `json:"algorithm"`
	API         string `json:"api,omitempty"`
	Evidence    string `json:"evidence"`
	Risk        Risk   `json:"risk"`
	Replacement string `json:"replacement,omitempty"`
	Note        string `json:"note,omitempty"`
}

type Dependency struct {
	GroupID       string `json:"groupId"`
	ArtifactID    string `json:"artifactId"`
	Version       string `json:"version"`
	SourceFile    string `json:"sourceFile"`
	CryptoRelated bool   `json:"cryptoRelated"`
	Note          string `json:"note,omitempty"`
}

// ConfigRef is a config/secret key reference - never stores values, only names.
type ConfigRef struct {
	File        string `json:"file"`
	Line        int    `json:"line"`
	Key         string `json:"key"`
	Canonical   string `json:"canonical"` // lowercased, separators stripped - for cross-service matching
	Placeholder bool   `json:"placeholder"`
}

// CallEdge is a caller->callee edge between repo-defined methods
// (call-graph-lite). Enables "who calls the crypto code" queries.
type CallEdge struct {
	Caller     string `json:"caller"`
	CallerFile string `json:"callerFile"`
	Callee     string `json:"callee"`
	CalleeFile string `json:"calleeFile"`
	Line       int    `json:"line"`
}

// ContractEdge links two services that reference the same key/config name -
// the first slice of the sign/verify contract graph.
type ContractEdge struct {
	Key        string   `json:"key"`
	Targets    []string `json:"targets"`
	Confidence string   `json:"confidence"`
	Note       string   `json:"note"`
}

type Summary struct {
	Total                int            `json:"total"`
	ByRisk               map[Risk]int   `json:"byRisk"`
	ByKind               map[Kind]int   `json:"byKind"`
	ByContext            map[string]int `json:"byContext,omitempty"`
	VulnerableAlgorithms []string       `json:"vulnerableAlgorithms"`
}

type ScanResult struct {
	ToolVersion  string         `json:"toolVersion"`
	Target       string         `json:"target"`
	StartedAt    time.Time      `json:"startedAt"`
	Findings     []Finding      `json:"findings"`
	Dependencies []Dependency   `json:"dependencies"`
	ConfigRefs   []ConfigRef    `json:"configRefs"`
	CallEdges    []CallEdge     `json:"callEdges,omitempty"`
	Summary      Summary        `json:"summary"`
}

// Report is the multi-target output - scans plus derived contract edges.
type Report struct {
	GeneratedAt   time.Time      `json:"generatedAt"`
	Scans         []ScanResult   `json:"scans"`
	ContractEdges []ContractEdge `json:"contractEdges"`
}
