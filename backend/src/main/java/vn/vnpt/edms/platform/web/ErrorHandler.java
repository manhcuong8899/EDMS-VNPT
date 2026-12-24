package vn.vnpt.edms.platform.web;

import java.util.UUID;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.ProblemDetail;
import org.springframework.http.ResponseEntity;
import org.springframework.web.ErrorResponse;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.context.request.async.AsyncRequestNotUsableException;
import vn.vnpt.edms.shared.AppException;

@RestControllerAdvice
public class ErrorHandler {
    private static final Logger log = LoggerFactory.getLogger(ErrorHandler.class);

    private static ResponseEntity<ProblemDetail> problem(int status, String code, String detail) {
        ProblemDetail p = ProblemDetail.forStatusAndDetail(HttpStatusCode.valueOf(status), detail);
        p.setProperty("code", code);
        return ResponseEntity.status(status).header("Content-Type", "application/problem+json").body(p);
    }

    @ExceptionHandler ResponseEntity<ProblemDetail> app(AppException e) { return problem(e.status(), e.code(), e.getMessage()); }

    @ExceptionHandler ResponseEntity<ProblemDetail> validation(MethodArgumentNotValidException e) {
        var f = e.getBindingResult().getFieldErrors();
        return problem(422, "KHONG_HOP_LE", f.isEmpty() ? "Dữ liệu chưa hợp lệ." : "Trường " + f.getFirst().getField() + ": " + f.getFirst().getDefaultMessage());
    }

    @ExceptionHandler ResponseEntity<ProblemDetail> integrity(DataIntegrityViolationException e) {
        log.warn("Vi phạm ràng buộc dữ liệu: {}", e.getMostSpecificCause().getMessage());
        return problem(409, "XUNG_DOT", "Dữ liệu bị trùng hoặc đang được sử dụng ở nơi khác. Hãy tải lại rồi thử lại.");
    }

    @ExceptionHandler void clientGone(AsyncRequestNotUsableException e) { }

    @ExceptionHandler ResponseEntity<ProblemDetail> other(Exception e) {
        if (e instanceof ErrorResponse r) return problem(r.getStatusCode().value(), "YEU_CAU_SAI", "Yêu cầu không hợp lệ.");
        if (e instanceof org.springframework.http.converter.HttpMessageNotReadableException) return problem(400, "YEU_CAU_SAI", "Dữ liệu gửi lên không đọc được.");
        String id = UUID.randomUUID().toString().substring(0, 8);
        log.error("Lỗi không lường trước {}", id, e);
        return problem(500, "LOI_HE_THONG", "Hệ thống gặp lỗi. Hãy thử lại; nếu vẫn lỗi, báo quản trị kèm mã " + id + ".");
    }
}
