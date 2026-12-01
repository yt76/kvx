package lsp

// TextDocumentSyncKind defines how the host (editor) should sync document changes to the language server.
type TextDocumentSyncKind int

const (
	SyncNone        TextDocumentSyncKind = 0
	SyncFull        TextDocumentSyncKind = 1
	SyncIncremental TextDocumentSyncKind = 2
)

// InitializeParams represents the parameters sent in an "initialize" request.
type InitializeParams struct {
	ProcessID        *int               `json:"processId,omitempty"`
	RootPath         string             `json:"rootPath,omitempty"`
	RootURI          string             `json:"rootUri,omitempty"`
	WorkspaceFolders []WorkspaceFolder  `json:"workspaceFolders,omitempty"`
	ClientInfo       *ClientInfo        `json:"clientInfo,omitempty"`
	Capabilities     ClientCapabilities `json:"capabilities,omitempty"`
}

// ClientCapabilities represents the subset of LSP client capabilities inspected by kvx.
type ClientCapabilities struct {
	Workspace WorkspaceClientCapabilities `json:"workspace,omitempty"`
}

// WorkspaceClientCapabilities holds workspace-related client capabilities.
type WorkspaceClientCapabilities struct {
	DidChangeWatchedFiles DidChangeWatchedFilesClientCapabilities `json:"didChangeWatchedFiles,omitempty"`
}

// DidChangeWatchedFilesClientCapabilities reports whether the client supports dynamic file watcher registration.
type DidChangeWatchedFilesClientCapabilities struct {
	DynamicRegistration bool `json:"dynamicRegistration,omitempty"`
}

// WorkspaceFolder represents a workspace folder sent by the client during initialize.
type WorkspaceFolder struct {
	URI  string `json:"uri"`
	Name string `json:"name,omitempty"`
}

// ClientInfo holds information about the editor/client.
type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
}

// InitializeResult is returned by the server in response to an "initialize" request.
type InitializeResult struct {
	Capabilities ServerCapabilities `json:"capabilities"`
	ServerInfo   *ServerInfo        `json:"serverInfo,omitempty"`
}

// ServerCapabilities declares the features supported by this language server.
type ServerCapabilities struct {
	TextDocumentSync       TextDocumentSyncKind   `json:"textDocumentSync,omitempty"`
	HoverProvider          bool                   `json:"hoverProvider,omitempty"`
	DefinitionProvider     bool                   `json:"definitionProvider,omitempty"`
	ReferencesProvider     bool                   `json:"referencesProvider,omitempty"`
	DocumentSymbolProvider    bool                   `json:"documentSymbolProvider,omitempty"`
	WorkspaceSymbolProvider   bool                   `json:"workspaceSymbolProvider,omitempty"`
	DocumentHighlightProvider bool                   `json:"documentHighlightProvider,omitempty"`
	FoldingRangeProvider      bool                   `json:"foldingRangeProvider,omitempty"`
	CallHierarchyProvider     bool                   `json:"callHierarchyProvider,omitempty"`
	InlayHintProvider         bool                   `json:"inlayHintProvider,omitempty"`
	CompletionProvider     *CompletionOptions     `json:"completionProvider,omitempty"`
	SignatureHelpProvider  *SignatureHelpOptions  `json:"signatureHelpProvider,omitempty"`
	SemanticTokensProvider *SemanticTokensOptions `json:"semanticTokensProvider,omitempty"`
}

// CompletionOptions configures completion behavior.
type CompletionOptions struct {
	TriggerCharacters []string `json:"triggerCharacters,omitempty"`
}

// SignatureHelpOptions configures signature help behavior.
type SignatureHelpOptions struct {
	TriggerCharacters []string `json:"triggerCharacters,omitempty"`
}

// SemanticTokensOptions configures semantic token support advertised by the server.
type SemanticTokensOptions struct {
	Legend SemanticTokensLegend `json:"legend"`
	Full   bool                 `json:"full"`
}

// SemanticTokensLegend maps token type and modifier indices to standard LSP names.
type SemanticTokensLegend struct {
	TokenTypes     []string `json:"tokenTypes"`
	TokenModifiers []string `json:"tokenModifiers"`
}

// ServerInfo holds metadata about this language server.
type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
}

// Position in a text document expressed as zero-based line and character offset.
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// Range in a text document expressed as start and end positions.
type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// TextDocumentItem represents a text document transferred from client to server.
type TextDocumentItem struct {
	URI        string `json:"uri"`
	LanguageID string `json:"languageId"`
	Version    int    `json:"version"`
	Text       string `json:"text"`
}

// TextDocumentIdentifier identifies a text document using its URI.
type TextDocumentIdentifier struct {
	URI string `json:"uri"`
}

// VersionedTextDocumentIdentifier denotes a specific version of a text document.
type VersionedTextDocumentIdentifier struct {
	URI     string `json:"uri"`
	Version int    `json:"version"`
}

// TextDocumentContentChangeEvent describes a change to a text document.
// When Range is nil, Text is considered the full new content of the document.
type TextDocumentContentChangeEvent struct {
	Range *Range `json:"range,omitempty"`
	Text  string `json:"text"`
}

// DidOpenTextDocumentParams is sent with "textDocument/didOpen".
type DidOpenTextDocumentParams struct {
	TextDocument TextDocumentItem `json:"textDocument"`
}

// DidChangeTextDocumentParams is sent with "textDocument/didChange".
type DidChangeTextDocumentParams struct {
	TextDocument   VersionedTextDocumentIdentifier  `json:"textDocument"`
	ContentChanges []TextDocumentContentChangeEvent `json:"contentChanges"`
}

// DidCloseTextDocumentParams is sent with "textDocument/didClose".
type DidCloseTextDocumentParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
}

// DiagnosticSeverity indicates the severity of a diagnostic.
type DiagnosticSeverity int

const (
	SeverityError       DiagnosticSeverity = 1
	SeverityWarning     DiagnosticSeverity = 2
	SeverityInformation DiagnosticSeverity = 3
	SeverityHint        DiagnosticSeverity = 4
)

// Diagnostic represents a compiler/parser error or warning at a source range.
type Diagnostic struct {
	Range    Range              `json:"range"`
	Severity DiagnosticSeverity `json:"severity,omitempty"`
	Source   string             `json:"source,omitempty"`
	Message  string             `json:"message"`
}

// PublishDiagnosticsParams is sent from server to client via "textDocument/publishDiagnostics".
type PublishDiagnosticsParams struct {
	URI         string       `json:"uri"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

// TextDocumentPositionParams is a parameter literal used in requests such as hover and definition.
type TextDocumentPositionParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

// ReferenceContext contains additional context for a "textDocument/references" request.
type ReferenceContext struct {
	IncludeDeclaration bool `json:"includeDeclaration"`
}

// ReferenceParams is sent with "textDocument/references".
type ReferenceParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
	Context      ReferenceContext       `json:"context"`
}

// Location represents a location inside a resource, such as a line inside a text file.
type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

// MarkupContent represents a string value with a specific markup kind ("plaintext" or "markdown").
type MarkupContent struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

// Hover is the result of a "textDocument/hover" request.
type Hover struct {
	Contents MarkupContent `json:"contents"`
	Range    *Range        `json:"range,omitempty"`
}

// DocumentSymbolParams is sent with "textDocument/documentSymbol".
type DocumentSymbolParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
}

// LSPSymbolKind defines numeric symbol kinds per the LSP specification.
type LSPSymbolKind int

const (
	LSPSymbolKindModule    LSPSymbolKind = 2
	LSPSymbolKindClass     LSPSymbolKind = 5
	LSPSymbolKindField     LSPSymbolKind = 8
	LSPSymbolKindInterface LSPSymbolKind = 11
	LSPSymbolKindFunction  LSPSymbolKind = 12
	LSPSymbolKindVariable  LSPSymbolKind = 13
	LSPSymbolKindConstant  LSPSymbolKind = 14
	LSPSymbolKindObject    LSPSymbolKind = 19
	LSPSymbolKindStruct    LSPSymbolKind = 23
)

// DocumentSymbol represents programming constructs like modules, ports, or nets in an outline.
type DocumentSymbol struct {
	Name           string           `json:"name"`
	Detail         string           `json:"detail,omitempty"`
	Kind           LSPSymbolKind    `json:"kind"`
	Range          Range            `json:"range"`
	SelectionRange Range            `json:"selectionRange"`
	Children       []DocumentSymbol `json:"children,omitempty"`
}

// CompletionParams is sent with "textDocument/completion".
type CompletionParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

// CompletionItemKind defines numeric completion item kinds per the LSP specification.
type CompletionItemKind int

const (
	CompletionKindFunction  CompletionItemKind = 3
	CompletionKindField     CompletionItemKind = 5
	CompletionKindVariable  CompletionItemKind = 6
	CompletionKindClass     CompletionItemKind = 7
	CompletionKindInterface CompletionItemKind = 8
	CompletionKindModule    CompletionItemKind = 9
	CompletionKindKeyword   CompletionItemKind = 14
	CompletionKindConstant  CompletionItemKind = 21
	CompletionKindStruct    CompletionItemKind = 22
)

// CompletionItem represents a completion suggestion returned by "textDocument/completion".
type CompletionItem struct {
	Label  string             `json:"label"`
	Kind   CompletionItemKind `json:"kind,omitempty"`
	Detail string             `json:"detail,omitempty"`
}

// SemanticTokensParams is sent with "textDocument/semanticTokens/full".
type SemanticTokensParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
}

// SemanticTokens holds the relative delta-encoded semantic token array.
type SemanticTokens struct {
	Data []uint32 `json:"data"`
}

// FoldingRangeParams is sent with "textDocument/foldingRange".
type FoldingRangeParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
}

// Standard LSP folding range kinds.
const (
	FoldingKindComment = "comment"
	FoldingKindImports = "imports"
	FoldingKindRegion  = "region"
)

// FoldingRange represents a foldable line range in a text document.
type FoldingRange struct {
	StartLine int    `json:"startLine"`
	EndLine   int    `json:"endLine"`
	Kind      string `json:"kind,omitempty"`
}

// SignatureHelpParams is sent with "textDocument/signatureHelp".
type SignatureHelpParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

// ParameterInformation represents a single parameter of a callable signature.
type ParameterInformation struct {
	Label string `json:"label"`
}

// SignatureInformation represents the signature of a callable (function, task, let, or module port/param list).
type SignatureInformation struct {
	Label         string                 `json:"label"`
	Documentation string                 `json:"documentation,omitempty"`
	Parameters    []ParameterInformation `json:"parameters,omitempty"`
}

// SignatureHelp is the result of a "textDocument/signatureHelp" request.
type SignatureHelp struct {
	Signatures      []SignatureInformation `json:"signatures"`
	ActiveSignature int                    `json:"activeSignature"`
	ActiveParameter int                    `json:"activeParameter"`
}

// FileChangeType defines the type of a file event in "workspace/didChangeWatchedFiles".
type FileChangeType int

const (
	FileChangeCreated FileChangeType = 1
	FileChangeChanged FileChangeType = 2
	FileChangeDeleted FileChangeType = 3
)

// FileEvent describes a single file create/change/delete event.
type FileEvent struct {
	URI  string         `json:"uri"`
	Type FileChangeType `json:"type"`
}

// DidChangeWatchedFilesParams is sent with "workspace/didChangeWatchedFiles".
type DidChangeWatchedFilesParams struct {
	Changes []FileEvent `json:"changes"`
}

// FileSystemWatcher configures a glob pattern watched by the client.
type FileSystemWatcher struct {
	GlobPattern string `json:"globPattern"`
	Kind        int    `json:"kind,omitempty"` // 1=Create | 2=Change | 4=Delete (7=all)
}

// DidChangeWatchedFilesRegistrationOptions is passed in client/registerCapability for file watching.
type DidChangeWatchedFilesRegistrationOptions struct {
	Watchers []FileSystemWatcher `json:"watchers"`
}

// Registration describes a single dynamic capability registration.
type Registration struct {
	ID              string `json:"id"`
	Method          string `json:"method"`
	RegisterOptions any    `json:"registerOptions,omitempty"`
}

// RegistrationParams is sent with "client/registerCapability".
type RegistrationParams struct {
	Registrations []Registration `json:"registrations"`
}

// CallHierarchyPrepareParams is sent with "textDocument/prepareCallHierarchy".
type CallHierarchyPrepareParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

// CallHierarchyItem represents a module, checker, program, or interface in the instance hierarchy tree.
type CallHierarchyItem struct {
	Name           string        `json:"name"`
	Kind           LSPSymbolKind `json:"kind"`
	Detail         string        `json:"detail,omitempty"`
	URI            string        `json:"uri"`
	Range          Range         `json:"range"`
	SelectionRange Range         `json:"selectionRange"`
}

// CallHierarchyIncomingCallsParams is sent with "callHierarchy/incomingCalls".
type CallHierarchyIncomingCallsParams struct {
	Item CallHierarchyItem `json:"item"`
}

// CallHierarchyIncomingCall represents a parent module instantiating the target module.
type CallHierarchyIncomingCall struct {
	From       CallHierarchyItem `json:"from"`
	FromRanges []Range           `json:"fromRanges"`
}

// CallHierarchyOutgoingCallsParams is sent with "callHierarchy/outgoingCalls".
type CallHierarchyOutgoingCallsParams struct {
	Item CallHierarchyItem `json:"item"`
}

// CallHierarchyOutgoingCall represents a child module instantiated by the source module.
type CallHierarchyOutgoingCall struct {
	To         CallHierarchyItem `json:"to"`
	FromRanges []Range           `json:"fromRanges"`
}

// WorkspaceSymbolParams is sent with "workspace/symbol".
type WorkspaceSymbolParams struct {
	Query string `json:"query"`
}

// SymbolInformation represents a symbol returned by "workspace/symbol".
type SymbolInformation struct {
	Name          string        `json:"name"`
	Kind          LSPSymbolKind `json:"kind"`
	Location      Location      `json:"location"`
	ContainerName string        `json:"containerName,omitempty"`
}

// DocumentHighlightKind defines the kind of a document highlight per LSP.
type DocumentHighlightKind int

const (
	DocumentHighlightKindText  DocumentHighlightKind = 1
	DocumentHighlightKindRead  DocumentHighlightKind = 2
	DocumentHighlightKindWrite DocumentHighlightKind = 3
)

// DocumentHighlight represents a range inside a text document to be highlighted.
type DocumentHighlight struct {
	Range Range                 `json:"range"`
	Kind  DocumentHighlightKind `json:"kind,omitempty"`
}

// InlayHintParams is sent with "textDocument/inlayHint".
type InlayHintParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Range        Range                  `json:"range"`
}

// InlayHintKind defines standard LSP inlay hint kinds.
type InlayHintKind int

const (
	InlayHintKindType      InlayHintKind = 1
	InlayHintKindParameter InlayHintKind = 2
)

// InlayHint represents a single inline hint displayed by the editor.
type InlayHint struct {
	Position     Position      `json:"position"`
	Label        string        `json:"label"`
	Kind         InlayHintKind `json:"kind,omitempty"`
	PaddingLeft  bool          `json:"paddingLeft,omitempty"`
	PaddingRight bool          `json:"paddingRight,omitempty"`
}




