package vn.vnpt.edms.platform.settings;

import java.time.OffsetDateTime;
import java.util.List;
import java.util.regex.Pattern;
import java.util.regex.PatternSyntaxException;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Component;
import org.springframework.transaction.annotation.Transactional;
import vn.vnpt.edms.platform.audit.Audit;
import vn.vnpt.edms.shared.AppException;
import vn.vnpt.edms.shared.CurrentUser;

/** Tham số vận hành, sửa trên giao diện quản trị. */
@Component
public class Settings {
    public record Item(String key, String value, String description, String groupName, String valueType, OffsetDateTime updatedAt) {}

    private final JdbcClient db;
    private final Audit audit;

    public Settings(JdbcClient db, Audit audit) {
        this.db = db;
        this.audit = audit;
    }

    public String get(String key) { return db.sql("select value from setting where key=?").param(key).query(String.class).single(); }
    public int getInt(String key) { return Integer.parseInt(get(key)); }
    public List<Item> all() { return db.sql("select key,value,description,group_name,value_type,updated_at from setting order by group_name,key").query(Item.class).list(); }

    @Transactional
    public void update(CurrentUser user, String key, String value) {
        user.require("SETTING_MANAGE");
        Item old = db.sql("select key,value,description,group_name,value_type,updated_at from setting where key=?").param(key).query(Item.class).optional().orElseThrow(() -> AppException.notFound("tham số"));
        if (old.valueType().equals("INT")) AppException.check(value.matches("[1-9]\\d{0,6}"), "Giá trị phải là số nguyên dương.");
        if (key.equals("naming.mode")) AppException.check(value.equals("BLOCK") || value.equals("WARN"), "Chỉ nhận BLOCK hoặc WARN.");
        if (key.startsWith("code.")) AppException.check(value.contains("{SO:"), "Quy tắc mã phải có thành phần số thứ tự, ví dụ {SO:4}.");
        if (key.equals("naming.regex")) {
            try {
                Pattern.compile(value);
            } catch (PatternSyntaxException e) {
                throw AppException.invalid("Biểu thức kiểm tra tên tệp không hợp lệ.");
            }
        }
        db.sql("update setting set value=?, updated_at=now(), updated_by=? where key=?").params(value, user.id(), key).update();
        audit.log(user, "SUA_THAM_SO", "SETTING", key, null, java.util.Map.of("truoc", old.value(), "sau", value));
    }
}
