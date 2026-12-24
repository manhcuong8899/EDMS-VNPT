package vn.vnpt.edms.shared;

import java.util.List;

public record Page<T>(List<T> items, long total) {
    public static int limit(int size) { return Math.clamp(size, 1, 200); }
    public static int offset(int page, int size) { return Math.max(page, 0) * limit(size); }
}
