package vn.vnpt.edms.shared;

import java.util.Set;

public record CurrentUser(long id, String username, String fullName, boolean partner, Set<String> permissions, boolean mustChangePassword) {
    public static final CurrentUser SYSTEM = new CurrentUser(0, "he-thong", "Hệ thống", false, Set.of(), false);

    public boolean has(String permission) { return permissions.contains(permission); }

    public void require(String permission) {
        if (!has(permission)) throw AppException.forbidden("Bạn chưa được cấp quyền thực hiện chức năng này.");
    }
}
