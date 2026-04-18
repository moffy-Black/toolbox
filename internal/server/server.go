package server

import (
	"github.com/kurokawa/devtoolbox-mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func New(version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{
		Name:    "devtoolbox",
		Version: version,
	}, nil)

	tools.RegisterJsonFormat(s)
	tools.RegisterRegexTest(s)
	tools.RegisterTimestampConvert(s)
	tools.RegisterBase64(s)
	tools.RegisterHtmlEscape(s)
	tools.RegisterHashGenerate(s)
	tools.RegisterUrlEncode(s)
	tools.RegisterPasswordRand(s)
	tools.RegisterUuidGenerate(s)
	tools.RegisterJwtDecode(s)

	return s
}
