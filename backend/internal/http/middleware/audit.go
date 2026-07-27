package middleware

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)

func AdminAudit(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions || c.Writer.Status() >= 400 {
			return
		}
		parts := strings.Split(strings.Trim(c.FullPath(), "/"), "/")
		resource := "administration"
		if len(parts) > 3 {
			resource = strings.ReplaceAll(parts[3], "-", "_")
		}
		verb := map[string]string{http.MethodPost: "create", http.MethodPatch: "update", http.MethodPut: "update", http.MethodDelete: "delete"}[c.Request.Method]
		action := resource + "." + verb
		if v, ok := c.Get("audit_action"); ok {
			if explicit, valid := v.(string); valid && explicit != "" {
				action = explicit
			}
		}
		targetID := ""
		if id := c.Param("id"); uuidPattern.MatchString(id) {
			targetID = id
		}
		_, _ = pool.Exec(c, `INSERT INTO audit_logs(actor_user_id,action,target_type,target_id,request_id,ip_address,user_agent,outcome)VALUES(NULLIF($1,'')::uuid,$2,$3,NULLIF($4,'')::uuid,$5,NULLIF($6,'')::inet,left($7,512),'success')`, AuthenticatedUserID(c), action, resource, targetID, c.GetString("request_id"), c.ClientIP(), c.Request.UserAgent())
	}
}
