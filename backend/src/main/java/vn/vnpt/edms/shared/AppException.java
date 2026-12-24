package vn.vnpt.edms.shared;

/** Lỗi nghiệp vụ, được trả về theo RFC 9457. */
public class AppException extends RuntimeException {
    private final int status;
    private final String code;

    public AppException(int status, String code, String message) {
        super(message);
        this.status = status;
        this.code = code;
    }

    public int status() { return status; }
    public String code() { return code; }

    public static AppException notFound(String what) { return new AppException(404, "KHONG_TIM_THAY", "Không tìm thấy " + what + " hoặc bạn không có quyền xem."); }
    public static AppException forbidden(String message) { return new AppException(403, "KHONG_CO_QUYEN", message); }
    public static AppException invalid(String message) { return new AppException(422, "KHONG_HOP_LE", message); }
    public static AppException conflict(String message) { return new AppException(409, "XUNG_DOT", message); }

    public static void check(boolean ok, String message) {
        if (!ok) throw invalid(message);
    }
}
