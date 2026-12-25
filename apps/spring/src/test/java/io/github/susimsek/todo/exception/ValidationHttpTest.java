package io.github.susimsek.todo.exception;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.patch;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;

import io.github.susimsek.todo.dto.CreateTodoRequest;
import io.github.susimsek.todo.dto.LoginRequest;
import io.github.susimsek.todo.dto.PatchTodoRequest;
import io.github.susimsek.todo.dto.UpdateTodoRequest;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Positive;
import jakarta.validation.constraints.PositiveOrZero;
import org.junit.jupiter.api.Test;
import org.springframework.context.support.ResourceBundleMessageSource;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;
import org.springframework.validation.beanvalidation.LocalValidatorFactoryBean;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import tools.jackson.databind.json.JsonMapper;

class ValidationHttpTest {
    private final JsonMapper mapper = JsonMapper.builder().build();

    private MockMvc mvc() {
        var messages = new ResourceBundleMessageSource();
        messages.setBasename("i18n/messages");
        messages.setDefaultEncoding("UTF-8");
        var validator = new LocalValidatorFactoryBean();
        validator.setValidationMessageSource(messages);
        validator.afterPropertiesSet();
        return MockMvcBuilders.standaloneSetup(new Endpoint())
                .setValidator(validator)
                .setControllerAdvice(new ApiExceptionHandler(messages))
                .build();
    }

    @Test
    void turkishAcceptLanguageLocalizesValidationErrors() throws Exception {
        var response =
                mvc().perform(
                                post("/validation/login")
                                        .header("Accept-Language", "tr")
                                        .contentType(MediaType.APPLICATION_JSON)
                                        .content("{\"username\":\"\",\"password\":\"secret\"}"))
                        .andReturn()
                        .getResponse();
        var body =
                mapper.readTree(
                        response.getContentAsString(java.nio.charset.StandardCharsets.UTF_8));
        assertEquals(422, response.getStatus());
        assertEquals("İşlenemeyen İçerik", body.get("title").asString());
        assertEquals(
                "Bir veya daha fazla alan doğrulamadan geçemedi.", body.get("detail").asString());
        assertEquals(
                "Bu alan boş bırakılamaz.",
                body.get("violations").get(0).get("message").asString());
    }

    @Test
    void invalidBodyAndParameterReturnProblemDetails() throws Exception {
        var mvc = mvc();
        for (var request :
                new org.springframework.test.web.servlet.request.MockHttpServletRequestBuilder[] {
                    post("/validation/login").contentType(MediaType.APPLICATION_JSON).content("{}"),
                    post("/validation/create")
                            .contentType(MediaType.APPLICATION_JSON)
                            .content("{}"),
                    get("/validation/page").param("page", "-1")
                }) {
            var response = mvc.perform(request).andReturn().getResponse();
            assertEquals(422, response.getStatus(), response.getContentAsString());
            assertTrue(response.getContentType().startsWith("application/problem+json"));
            assertEquals(
                    "VALIDATION_ERROR",
                    mapper.readTree(response.getContentAsString()).get("code").asString());
        }
    }

    @Test
    void violationsHaveStableCodes() throws Exception {
        var mvc = mvc();
        var missing =
                mvc.perform(
                                post("/validation/login")
                                        .contentType(MediaType.APPLICATION_JSON)
                                        .content("{\"username\":\"\",\"password\":\"secret\"}"))
                        .andReturn()
                        .getResponse();
        assertEquals(
                "REQUIRED",
                mapper.readTree(missing.getContentAsString())
                        .get("violations")
                        .get(0)
                        .get("code")
                        .asString());

        var tooLong =
                mvc.perform(
                                post("/validation/login")
                                        .contentType(MediaType.APPLICATION_JSON)
                                        .content(
                                                "{\"username\":\""
                                                        + "x".repeat(65)
                                                        + "\",\"password\":\"secret\"}"))
                        .andReturn()
                        .getResponse();
        assertEquals(
                "INVALID_VALUE",
                mapper.readTree(tooLong.getContentAsString())
                        .get("violations")
                        .get(0)
                        .get("code")
                        .asString());

        for (String title : new String[] {"  ", "\u2003"}) {
            var blankPatch =
                    mvc.perform(
                                    patch("/validation/todo/1")
                                            .contentType(MediaType.APPLICATION_JSON)
                                            .content("{\"title\":\"" + title + "\"}"))
                            .andReturn()
                            .getResponse();
            assertEquals(422, blankPatch.getStatus());
            assertEquals(
                    "INVALID_VALUE",
                    mapper.readTree(blankPatch.getContentAsString())
                            .get("violations")
                            .get(0)
                            .get("code")
                            .asString());
        }

        var invalidNumber =
                mvc.perform(get("/validation/page").param("page", "-1")).andReturn().getResponse();
        assertEquals(
                "INVALID_VALUE",
                mapper.readTree(invalidNumber.getContentAsString())
                        .get("violations")
                        .get(0)
                        .get("code")
                        .asString());
    }

    @Test
    void missingNullAndEmptyPasswordUseEmptyCode() throws Exception {
        var mvc = mvc();
        for (String body :
                new String[] {
                    "{\"username\":\"valid\"}",
                    "{\"username\":\"valid\",\"password\":null}",
                    "{\"username\":\"valid\",\"password\":\"\"}"
                }) {
            var response =
                    mvc.perform(
                                    post("/validation/login")
                                            .contentType(MediaType.APPLICATION_JSON)
                                            .content(body))
                            .andReturn()
                            .getResponse();
            assertEquals(422, response.getStatus());
            assertEquals(
                    "EMPTY",
                    mapper.readTree(response.getContentAsString())
                            .get("violations")
                            .get(0)
                            .get("code")
                            .asString());
        }
    }

    @Test
    void omittedOrNullCompletedDefaultsToFalse() throws Exception {
        var mvc = mvc();
        for (String body :
                new String[] {"{\"title\":\"task\"}", "{\"title\":\"task\",\"completed\":null}"}) {
            var response =
                    mvc.perform(
                                    post("/validation/create")
                                            .contentType(MediaType.APPLICATION_JSON)
                                            .content(body))
                            .andReturn()
                            .getResponse();
            assertEquals(200, response.getStatus(), response.getContentAsString());
            assertEquals("false", response.getContentAsString());
        }
    }

    @Test
    void titleLengthIncludesBoundaryWhitespace() throws Exception {
        var mvc = mvc();
        String validTitle = " " + "x".repeat(198) + " ";
        String tooLongTitle = " " + "x".repeat(200) + " ";
        record TitleCase(String title, int status) {}
        for (var test :
                new TitleCase[] {
                    new TitleCase(validTitle, 200), new TitleCase(tooLongTitle, 422)
                }) {
            var response =
                    mvc.perform(
                                    post("/validation/create")
                                            .contentType(MediaType.APPLICATION_JSON)
                                            .content(
                                                    "{\"title\":\""
                                                            + test.title()
                                                            + "\",\"completed\":false}"))
                            .andReturn()
                            .getResponse();
            assertEquals(test.status(), response.getStatus());
        }
    }

    @Test
    void postgresTextRejectsNullCharacter() throws Exception {
        var mvc = mvc();
        for (var request :
                new org.springframework.test.web.servlet.request.MockHttpServletRequestBuilder[] {
                    post("/validation/login")
                            .contentType(MediaType.APPLICATION_JSON)
                            .content("{\"username\":\"a\\u0000b\",\"password\":\"secret\"}"),
                    post("/validation/create")
                            .contentType(MediaType.APPLICATION_JSON)
                            .content("{\"title\":\"a\\u0000b\"}")
                }) {
            var response = mvc.perform(request).andReturn().getResponse();
            assertEquals(422, response.getStatus(), response.getContentAsString());
        }
    }

    @Test
    void putRequiresBothEditableFields() throws Exception {
        var mvc = mvc();
        for (String body :
                new String[] {
                    "{\"title\":\"task\"}",
                    "{\"completed\":false}",
                    "{\"title\":\"task\",\"completed\":null}"
                }) {
            var response =
                    mvc.perform(
                                    org.springframework.test.web.servlet.request
                                            .MockMvcRequestBuilders.put("/validation/todo/1")
                                            .contentType(MediaType.APPLICATION_JSON)
                                            .content(body))
                            .andReturn()
                            .getResponse();
            assertEquals(422, response.getStatus(), response.getContentAsString());
        }
        var response =
                mvc.perform(
                                org.springframework.test.web.servlet.request.MockMvcRequestBuilders
                                        .put("/validation/todo/1")
                                        .contentType(MediaType.APPLICATION_JSON)
                                        .content("{\"title\":\"task\",\"completed\":false}"))
                        .andReturn()
                        .getResponse();
        assertEquals(200, response.getStatus(), response.getContentAsString());
    }

    @Test
    void patchAcceptsOmittedOrNullFields() throws Exception {
        var mvc = mvc();
        for (String body :
                new String[] {
                    "{\"title\":null,\"completed\":true}",
                    "{\"title\":\"valid\",\"completed\":null}",
                    "{\"title\":\"valid\"}",
                    "{\"completed\":false}"
                }) {
            var response =
                    mvc.perform(
                                    patch("/validation/todo/1")
                                            .contentType(MediaType.APPLICATION_JSON)
                                            .content(body))
                            .andReturn()
                            .getResponse();
            assertEquals(200, response.getStatus(), response.getContentAsString());
        }
    }

    @Test
    void distinctConstraintsAreReportedForMethodValidation() throws Exception {
        String title = "x".repeat(201) + "\\u0000";
        var response =
                mvc().perform(
                                patch("/validation/todo/1")
                                        .contentType(MediaType.APPLICATION_JSON)
                                        .content("{\"title\":\"" + title + "\"}"))
                        .andReturn()
                        .getResponse();
        assertEquals(422, response.getStatus(), response.getContentAsString());
        var violations = mapper.readTree(response.getContentAsString()).get("violations");
        assertEquals(2, violations.size());
        assertTrue(
                violations.toString().contains("This field must contain at most 200 characters."));
        assertTrue(violations.toString().contains("This field must not contain a null character."));
    }

    @Test
    void constraintMessagesDescribeTheActualViolation() throws Exception {
        var mvc = mvc();
        for (String[] test :
                new String[][] {
                    {"{\"username\":\"\",\"password\":\"secret\"}", "This field is required."},
                    {"{\"username\":\"valid\",\"password\":\"\"}", "This field is required."},
                    {
                        "{\"username\":\"" + "x".repeat(65) + "\",\"password\":\"secret\"}",
                        "This field must contain at most 64 characters."
                    },
                    {
                        "{\"username\":\"valid\",\"password\":\"" + "x".repeat(65) + "\"}",
                        "This field must contain at most 64 characters."
                    },
                    {
                        "{\"username\":\"x\\u0000\",\"password\":\"secret\"}",
                        "This field must not contain a null character."
                    }
                }) {
            var response =
                    mvc.perform(
                                    post("/validation/login")
                                            .contentType(MediaType.APPLICATION_JSON)
                                            .content(test[0]))
                            .andReturn()
                            .getResponse();
            assertEquals(422, response.getStatus(), response.getContentAsString());
            assertTrue(
                    response.getContentAsString().contains(test[1]), response.getContentAsString());
        }
        var response =
                mvc.perform(
                                post("/validation/login")
                                        .contentType(MediaType.APPLICATION_JSON)
                                        .content("{\"username\":\"valid\",\"password\":\"   \"}"))
                        .andReturn()
                        .getResponse();
        assertEquals(200, response.getStatus());
    }

    @RestController
    static class Endpoint {
        @PostMapping("/validation/login")
        void login(@Valid @RequestBody LoginRequest input) {
            // Validation is the behavior under test.
        }

        @PostMapping("/validation/create")
        boolean create(@Valid @RequestBody CreateTodoRequest input) {
            return input.completed();
        }

        @GetMapping("/validation/page")
        void page(@PositiveOrZero @RequestParam int page) {
            // Validation is the behavior under test.
        }

        @PutMapping("/validation/todo/{id}")
        void putTodo(@Positive @PathVariable long id, @Valid @RequestBody UpdateTodoRequest input) {
            // Validation is the behavior under test.
        }

        @PatchMapping("/validation/todo/{id}")
        void patchTodo(
                @Positive @PathVariable long id, @Valid @RequestBody PatchTodoRequest input) {
            // Validation is the behavior under test.
        }
    }
}
