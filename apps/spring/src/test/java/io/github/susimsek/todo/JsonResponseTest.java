package io.github.susimsek.todo;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;

import io.github.susimsek.todo.dto.LoginRequest;
import io.github.susimsek.todo.dto.TodoResponse;
import org.junit.jupiter.api.Test;
import org.springframework.boot.autoconfigure.AutoConfigurations;
import org.springframework.boot.jackson.autoconfigure.JacksonAutoConfiguration;
import org.springframework.boot.test.context.ConfigDataApplicationContextInitializer;
import org.springframework.boot.test.context.runner.ApplicationContextRunner;
import org.springframework.http.HttpStatus;
import org.springframework.http.ProblemDetail;
import tools.jackson.databind.json.JsonMapper;

class JsonResponseTest {
    @Test
    void applicationJsonSettingsOmitNullButKeepFalseAndIgnoreUnknownInput() {
        new ApplicationContextRunner()
                .withInitializer(new ConfigDataApplicationContextInitializer())
                .withConfiguration(AutoConfigurations.of(JacksonAutoConfiguration.class))
                .run(
                        context -> {
                            var mapper = context.getBean(JsonMapper.class);
                            var response =
                                    mapper.readTree(
                                            mapper.writeValueAsString(
                                                    new TodoResponse(
                                                            null, null, false, null, null)));
                            assertFalse(response.has("id"));
                            assertFalse(response.has("title"));
                            assertFalse(response.has("createdAt"));
                            assertFalse(response.has("updatedAt"));
                            assertFalse(response.get("completed").asBoolean());
                            var problem =
                                    mapper.readTree(
                                            mapper.writeValueAsString(
                                                    ProblemDetail.forStatus(
                                                            HttpStatus.BAD_REQUEST)));
                            assertFalse(problem.has("detail"));
                            assertFalse(problem.has("instance"));
                            assertFalse(problem.has("properties"));
                            var input =
                                    mapper.readValue(
                                            "{\"username\":\"user\",\"password\":\"secret\",\"extra\":true}",
                                            LoginRequest.class);
                            assertEquals("user", input.username());
                        });
    }
}
