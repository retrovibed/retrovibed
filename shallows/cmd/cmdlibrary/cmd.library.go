package cmdlibrary

type cmdImports struct {
	Directory importDirectory `cmd:"" help:"import files from a directory into the library"`
	JSONL     importJSONL     `cmd:"" help:"import library records and file data from a JSONL stream"`
}

type cmdExports struct {
	Query exportQuery `cmd:"" help:"export library records as known media queries in JSONL to stdout, the input of media known query"`
	Media exportJSONL `cmd:"" help:"export library records and file data as JSONL to stdout"`
}

type Commands struct {
	Import     cmdImports    `cmd:"" help:"import media using various strategies"`
	Export     cmdExports    `cmd:"" help:"export library records using various strategies"`
	Publish    cmdPublish    `cmd:"" help:"publish a library content"`
	Autoimport cmdAutoimport `cmd:"" help:"manage directories monitored for automatic import into the library"`
}
