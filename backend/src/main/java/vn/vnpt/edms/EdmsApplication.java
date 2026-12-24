package vn.vnpt.edms;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.scheduling.annotation.EnableScheduling;

@SpringBootApplication
@EnableScheduling
public class EdmsApplication {
    public static void main(String[] args) {
        SpringApplication.run(EdmsApplication.class, args);
    }
}
