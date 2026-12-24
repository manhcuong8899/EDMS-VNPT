package vn.vnpt.edms.platform.storage;

import java.io.DataOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.InetSocketAddress;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;

/** Quét mã độc bằng ClamAV (lệnh INSTREAM). Chưa cấu hình thì ghi rõ là chưa quét. */
@Component
public class VirusScanner {
    public enum Result { CLEAN, INFECTED, NOT_SCANNED }

    private final String host;
    private final int port;

    public VirusScanner(@Value("${edms.clamav.host}") String host, @Value("${edms.clamav.port}") int port) {
        this.host = host;
        this.port = port;
    }

    public Result scan(Path file) throws IOException {
        if (host.isBlank()) return Result.NOT_SCANNED;
        try (Socket s = new Socket(); InputStream in = Files.newInputStream(file)) {
            s.connect(new InetSocketAddress(host, port), 5000);
            s.setSoTimeout(300_000);
            DataOutputStream out = new DataOutputStream(s.getOutputStream());
            out.write("zINSTREAM\0".getBytes(StandardCharsets.US_ASCII));
            byte[] buf = new byte[65536];
            for (int n; (n = in.read(buf)) > 0; ) {
                out.writeInt(n);
                out.write(buf, 0, n);
            }
            out.writeInt(0);
            out.flush();
            String reply = new String(s.getInputStream().readAllBytes(), StandardCharsets.US_ASCII);
            if (reply.contains("FOUND")) return Result.INFECTED;
            if (reply.contains("OK")) return Result.CLEAN;
            throw new IOException("ClamAV trả lời không hợp lệ: " + reply.trim());
        }
    }
}
