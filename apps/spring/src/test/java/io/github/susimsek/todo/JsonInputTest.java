package io.github.susimsek.todo;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import io.github.susimsek.todo.dto.CreateTodoRequest;
import io.github.susimsek.todo.dto.LoginRequest;
import io.github.susimsek.todo.dto.LoginResponse;
import io.github.susimsek.todo.dto.PatchTodoRequest;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.DatabindException;
import tools.jackson.databind.json.JsonMapper;

class JsonInputTest {
    private final JsonMapper mapper;

    JsonInputTest() {
        var builder = JsonMapper.builder();
        new TodoApplication().strictStringInputs().customize(builder);
        mapper = builder.build();
    }

    @Test
    void stringFieldsRejectOtherJsonTypes() {
        for (String value : new String[] {"42", "1.5", "true", "[]", "{}"}) {
            assertThrows(
                    DatabindException.class,
                    () ->
                            mapper.readValue(
                                    "{\"username\":" + value + ",\"password\":\"secret\"}",
                                    LoginRequest.class));
            assertThrows(
                    DatabindException.class,
                    () ->
                            mapper.readValue(
                                    "{\"username\":\"user\",\"password\":" + value + "}",
                                    LoginRequest.class));
            assertThrows(
                    DatabindException.class,
                    () -> mapper.readValue("{\"title\":" + value + "}", CreateTodoRequest.class));
            assertThrows(
                    DatabindException.class,
                    () -> mapper.readValue("{\"title\":" + value + "}", PatchTodoRequest.class));
        }
        assertEquals("42", mapper.readValue("{\"title\":\"42\"}", CreateTodoRequest.class).title());
    }

    @Test
    void loginResponseUsesCamelCase() {
        var json =
                mapper.readTree(
                        mapper.writeValueAsString(
                                new LoginResponse("Bearer", "token", 1800, "refresh")));
        assertEquals("Bearer", json.get("tokenType").asString());
        assertEquals("token", json.get("accessToken").asString());
        assertEquals(1800, json.get("expiresIn").asInt());
    }
}
