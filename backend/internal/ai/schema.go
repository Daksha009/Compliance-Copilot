package ai

// Gemini supports OpenAPI-subset response schemas. Providing one forces the
// model into our shape — far more reliable than prose instructions alone.
// Keep this structure aligned with struct tags in Analysis.

type schema struct {
	Type       string             `json:"type,omitempty"`
	Properties map[string]*schema `json:"properties,omitempty"`
	Items      *schema            `json:"items,omitempty"`
	Enum       []string           `json:"enum,omitempty"`
	Required   []string           `json:"required,omitempty"`
	Format     string             `json:"format,omitempty"`
}

func responseSchema() *schema {
	taskSchema := &schema{
		Type: "OBJECT",
		Properties: map[string]*schema{
			"title":         {Type: "STRING"},
			"description":   {Type: "STRING"},
			"owner":         {Type: "STRING"},
			"deadline_days": {Type: "INTEGER"},
		},
		Required: []string{"title", "description", "owner", "deadline_days"},
	}

	return &schema{
		Type: "OBJECT",
		Properties: map[string]*schema{
			"summary":         {Type: "STRING"},
			"affected_areas":  {Type: "ARRAY", Items: &schema{Type: "STRING"}},
			"risk_level":      {Type: "STRING", Enum: []string{"LOW", "MEDIUM", "HIGH"}},
			"risk_score":      {Type: "INTEGER"},
			"impact_factor":   {Type: "INTEGER"},
			"urgency_factor":  {Type: "INTEGER"},
			"penalty_factor":  {Type: "INTEGER"},
			"rationale":       {Type: "STRING"},
			"tasks":           {Type: "ARRAY", Items: taskSchema},
		},
		Required: []string{"summary", "affected_areas", "risk_level", "risk_score",
			"impact_factor", "urgency_factor", "penalty_factor", "tasks"},
	}
}

// ---- Gemini wire types ----

type geminiRequest struct {
	Contents         []geminiContent  `json:"contents"`
	GenerationConfig generationConfig `json:"generationConfig"`
	SafetySettings   []safetySetting  `json:"safetySettings,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type generationConfig struct {
	Temperature      float64 `json:"temperature"`
	TopP             float64 `json:"topP"`
	MaxOutputTokens  int     `json:"maxOutputTokens"`
	ResponseMimeType string  `json:"responseMimeType"`
	ResponseSchema   *schema `json:"responseSchema,omitempty"`
}

type safetySetting struct {
	Category  string `json:"category"`
	Threshold string `json:"threshold"`
}

func defaultSafety() []safetySetting {
	// Loosen defaults — regulatory content sometimes trips sensitivity filters.
	return []safetySetting{
		{Category: "HARM_CATEGORY_HATE_SPEECH", Threshold: "BLOCK_ONLY_HIGH"},
		{Category: "HARM_CATEGORY_DANGEROUS_CONTENT", Threshold: "BLOCK_ONLY_HIGH"},
		{Category: "HARM_CATEGORY_HARASSMENT", Threshold: "BLOCK_ONLY_HIGH"},
		{Category: "HARM_CATEGORY_SEXUALLY_EXPLICIT", Threshold: "BLOCK_ONLY_HIGH"},
	}
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}
