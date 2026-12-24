package vn.vnpt.edms.platform.mail;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.mail.SimpleMailMessage;
import org.springframework.mail.javamail.JavaMailSender;
import org.springframework.stereotype.Component;

@Component
public class Mailer {
    private final JavaMailSender sender;
    private final String host;
    private final String from;

    public Mailer(JavaMailSender sender, @Value("${spring.mail.host:}") String host, @Value("${edms.mail-from}") String from) {
        this.sender = sender;
        this.host = host;
        this.from = from;
    }

    public boolean configured() { return !host.isBlank() && !from.isBlank(); }

    public void send(String to, String subject, String text) {
        SimpleMailMessage m = new SimpleMailMessage();
        m.setFrom(from);
        m.setTo(to);
        m.setSubject(subject);
        m.setText(text);
        sender.send(m);
    }
}
