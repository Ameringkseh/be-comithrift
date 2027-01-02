package middleware

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

type auditLogEntry struct {
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	ActorID   string `json:"actor_id"`
	Role      string `json:"role"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	ObjectID  string `json:"object_id,omitempty"`
	Status    int    `json:"status"`
	Result    string `json:"result"`
	LatencyMS int64  `json:"latency_ms"`
}

// AuditLog mencatat aktivitas penting (checkout, endpoint admin, penolakan 401/403)
// dalam format JSON terstruktur tanpa mencetak password, token JWT, atau header rahasia.
func AuditLog() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()

		status := c.Response().StatusCode()
		if err != nil {
			if fe, ok := err.(*fiber.Error); ok {
				status = fe.Code
			} else {
				status = fiber.StatusInternalServerError
			}
		}

		actorID, _ := c.Locals("user_id").(string)
		if actorID == "" {
			actorID = "anonymous"
		}
		role, _ := c.Locals("peran").(string)
		if role == "" {
			role = "Publik"
		}

		result := "SUCCESS"
		if status >= 500 {
			result = "SERVER_ERROR"
		} else if status >= 400 {
			result = "DENIED_OR_INVALID"
		}

		entry := auditLogEntry{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Type:      "AUDIT",
			ActorID:   actorID,
			Role:      role,
			Method:    c.Method(),
			Path:      c.Path(),
			ObjectID:  c.Params("id"),
			Status:    status,
			Result:    result,
			LatencyMS: time.Since(start).Milliseconds(),
		}

		if raw, marshalErr := json.Marshal(entry); marshalErr == nil {
			log.Println(string(raw))
		}

		return err
	}
}
