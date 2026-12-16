package wecom

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/chenhg5/cc-connect/core"
)

// wecomMaxCardButtons is WeCom's template_card button_list limit.
const wecomMaxCardButtons = 6

// shouldFallbackCardToMarkdown returns true when a core.Card cannot be safely
// rendered as a WeCom template_card. WeCom caps horizontal_content_list at 6
// entries (with 5-char keynames) and rejects larger lists like /list with
// errcode=42035, and caps button_list at 6 buttons.
func shouldFallbackCardToMarkdown(card *core.Card) bool {
	if card == nil {
		return false
	}
	buttonCount := 0
	for _, elem := range card.Elements {
		switch e := elem.(type) {
		case core.CardListItem:
			return true
		case core.CardActions:
			buttonCount += len(e.Buttons)
		}
	}
	return buttonCount > wecomMaxCardButtons
}

// renderWeComCardMarkdown renders a core.Card into CommonMark-friendly Markdown
// for WeCom's stream/markdown renderer. Unlike Card.RenderText() (which joins
// CardListItem rows with single newlines that CommonMark collapses into one
// paragraph and appends non-clickable [btn] text), this emits proper "- " list
// items so every row breaks cleanly on WeCom clients.
func renderWeComCardMarkdown(card *core.Card) string {
	if card == nil {
		return ""
	}
	var sb strings.Builder
	if card.Header != nil && strings.TrimSpace(card.Header.Title) != "" {
		sb.WriteString("### ")
		sb.WriteString(strings.TrimSpace(card.Header.Title))
		sb.WriteString("\n\n")
	}

	inList := false
	endList := func() {
		if inList {
			sb.WriteString("\n")
			inList = false
		}
	}

	for _, elem := range card.Elements {
		switch e := elem.(type) {
		case core.CardListItem:
			text := strings.TrimSpace(e.Text)
			if text == "" {
				continue
			}
			sb.WriteString("- ")
			sb.WriteString(text)
			sb.WriteString("\n")
			inList = true
		case core.CardMarkdown:
			endList()
			if text := strings.TrimSpace(e.Content); text != "" {
				sb.WriteString(text)
				sb.WriteString("\n\n")
			}
		case core.CardDivider:
			endList()
			sb.WriteString("---\n\n")
		case core.CardSelect:
			endList()
			if e.Placeholder != "" {
				sb.WriteString("**")
				sb.WriteString(e.Placeholder)
				sb.WriteString("**\n\n")
			}
			for _, opt := range e.Options {
				sb.WriteString("- ")
				sb.WriteString(opt.Text)
				sb.WriteString("\n")
			}
			sb.WriteString("\n")
		case core.CardNote:
			endList()
			if text := strings.TrimSpace(e.Text); text != "" {
				sb.WriteString(text)
				sb.WriteString("\n\n")
			}
		case core.CardActions:
			// Omit non-clickable pseudo-buttons in WeCom markdown fallback.
			endList()
		}
	}

	return strings.TrimRight(sb.String(), "\n")
}

// buildWeComTemplateCard converts a core.Card into a WeCom template_card payload.
func buildWeComTemplateCard(card *core.Card) (map[string]any, error) {
	if card == nil {
		return nil, fmt.Errorf("wecom: nil card")
	}

	payload := make(map[string]any)

	// Main Title
	if card.Header != nil && card.Header.Title != "" {
		payload["main_title"] = map[string]string{
			"title": card.Header.Title,
		}
	}

	var subTexts []string
	var buttons []map[string]any
	var horizontalList []map[string]string

	for _, elem := range card.Elements {
		switch e := elem.(type) {
		case core.CardMarkdown:
			if strings.TrimSpace(e.Content) != "" {
				subTexts = append(subTexts, e.Content)
			}
		case core.CardNote:
			if strings.TrimSpace(e.Text) != "" {
				subTexts = append(subTexts, e.Text)
			}
		case core.CardListItem:
			item := map[string]string{}
			if e.Text != "" {
				item["keyname"] = e.Text
			}
			if e.BtnText != "" {
				item["value"] = e.BtnText
			}
			if len(item) > 0 {
				horizontalList = append(horizontalList, item)
			}
		case core.CardActions:
			for _, btn := range e.Buttons {
				style := 2 // default
				switch btn.Type {
				case "primary":
					style = 1
				case "danger":
					style = 3
				}
				buttons = append(buttons, map[string]any{
					"text":  btn.Text,
					"style": style,
					"key":   btn.Value,
				})
			}
		}
	}

	if len(subTexts) > 0 {
		payload["sub_title_text"] = strings.Join(subTexts, "\n\n")
	}

	if len(horizontalList) > 0 {
		payload["horizontal_content_list"] = horizontalList
	}

	// Always add card_action default
	payload["card_action"] = map[string]any{
		"type": 0,
	}

	if len(buttons) > 0 {
		payload["card_type"] = "button_interaction"
		payload["button_list"] = buttons
		// WeCom marks task_id required for button_interaction and rejects the
		// message without it (errcode non-zero). On the WebSocket ReplyCard path
		// the frame is fire-and-forget, so the permission prompt simply never
		// reaches the user.
		payload["task_id"] = newCardTaskID()
		// main_title.title is required for button_interaction as well. Cards
		// normally carry a header; this keeps a header-less button card
		// deliverable instead of dropping its prompt.
		if payload["main_title"] == nil {
			payload["main_title"] = map[string]string{"title": defaultButtonCardTitle}
		}
	} else {
		payload["card_type"] = "text_notice"
		// text_notice requires sub_title_text or main_title
		if payload["main_title"] == nil && payload["sub_title_text"] == nil {
			payload["sub_title_text"] = " "
		}
	}

	return payload, nil
}

// defaultButtonCardTitle is the main_title used for button cards that arrive
// without a header; WeCom requires the field for card_type=button_interaction.
const defaultButtonCardTitle = "CC-Connect"

// newCardTaskID builds a template_card.task_id. WeCom requires one per
// button_interaction card, allows only digits, letters and "_-@", caps it at
// 128 bytes, and requires each task id to be unique per app, so a timestamp is
// combined with random bytes.
func newCardTaskID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("cc_%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("cc_%d_%x", time.Now().UnixNano(), b)
}

// parseWeComPermissionResponse converts WeCom button event_key (e.g. perm:allow, perm:deny)
// into standard permission response strings ("allow", "deny", "allow all", "deny all").
// Returns response text and whether it was a permission response.
func parseWeComPermissionResponse(eventKey string) (string, bool) {
	switch eventKey {
	case "perm:allow":
		return "allow", true
	case "perm:deny":
		return "deny", true
	case "perm:allow_all":
		return "allow all", true
	case "perm:deny_all":
		return "deny all", true
	}
	return eventKey, false
}
