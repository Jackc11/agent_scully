package tools

var ToolDefinitions = []map[string]any{
	{
		"type": "function",
		"function": map[string]any{
			"name":        "web_search",
			"description": "Search the web using DuckDuckGo for current events, facts, or URLs. Returns numbered sources with URLs that you must cite in your answer.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "The search query string.",
					},
				},
				"required": []string{"query"},
			},
		},
	},
	{
		"type": "function",
		"function": map[string]any{
			"name":        "read_webpage",
			"description": "Open a specific webpage URL and read the full text content inside it. Cite the returned URL when you use its information.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"url": map[string]any{
						"type":        "string",
						"description": "The full http or https URL to read.",
					},
				},
				"required": []string{"url"},
			},
		},
	},
	{
		"type": "function",
		"function": map[string]any{
			"name":        "read_file",
			"description": "Read the contents of a file at the given filepath.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filepath": map[string]any{
						"type":        "string",
						"description": "Path to the file to read",
					},
				},
				"required": []string{"filepath"},
			},
		},
	},
	{
		"type": "function",
		"function": map[string]any{
			"name":        "write_file",
			"description": "Write or overwrite content to a file at the given filepath.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filepath": map[string]any{
						"type":        "string",
						"description": "Path to the file to write",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Full content to write into the file",
					},
				},
				"required": []string{"filepath", "content"},
			},
		},
	},
	{
		"type": "function",
		"function": map[string]any{
			"name":        "run_shell",
			"description": "Execute a shell command on the host system and return its stdout and stderr.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{
						"type":        "string",
						"description": "The shell command to run (e.g., 'ls -l')",
					},
				},
				"required": []string{"command"},
			},
		},
	},
}
