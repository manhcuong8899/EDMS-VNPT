package vn.vnpt.edms.platform.audit;

import java.util.Map;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Component;
import org.springframework.web.context.request.RequestContextHolder;
import org.springframework.web.context.request.ServletRequestAttributes;
import tools.jackson.databind.ObjectMapper;
import vn.vnpt.edms.shared.CurrentUser;

/** Nhật ký thao tác chỉ ghi thêm; CSDL chặn sửa và xoá. */
@Component
public class Audit {
    private final JdbcClient db;
    private final ObjectMapper json;

    public Audit(JdbcClient db, ObjectMapper json) {
        this.db = db;
        this.json = json;
    }

    public void log(CurrentUser user, String action, String objectType, Object objectId, Long projectId, Map<String, ?> detail) {
        String ip = RequestContextHolder.getRequestAttributes() instanceof ServletRequestAttributes a ? a.getRequest().getRemoteAddr() : null;
        db.sql("insert into audit_log(user_id,username,action,object_type,object_id,project_id,detail,ip) values(?,?,?,?,?,?,?::jsonb,?)")
            .params(user.id() == 0 ? null : user.id(), user.username(), action, objectType, objectId == null ? null : objectId.toString(), projectId, json.writeValueAsString(detail), ip)
            .update();
    }
}
