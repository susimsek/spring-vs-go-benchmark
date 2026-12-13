package io.github.susimsek.todo.exception;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.options;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.put;

import io.github.susimsek.todo.security.SecurityProblemSupport;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Instant;
import org.junit.jupiter.api.Test;
import org.springframework.context.support.ResourceBundleMessageSource;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.MediaType;
import org.springframework.http.ProblemDetail;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.mock.web.MockHttpServletResponse;
import org.springframework.security.authentication.InsufficientAuthenticationException;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.MvcResult;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;
import org.springframework.web.ErrorResponseException;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.context.request.ServletWebRequest;
import org.springframework.web.servlet.ModelAndView;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

class ProblemContractTest {
    private final MockMvc mvc =
            MockMvcBuilders.standaloneSetup(new ErrorController())
                    .setControllerAdvice(new ApiExceptionHandler(messages()))
                    .build();
    private final JsonMapper json = JsonMapper.builder().build();

    private static ResourceBundleMessageSource messages() {
        var source = new ResourceBundleMessageSource();
        source.setBasename("i18n/messages");
        source.setDefaultEncoding("UTF-8");
        source.setFallbackToSystemLocale(false);
        return source;
    }

    record Expected(int status, String code, String title, String detail) {}

    @Test
    void problemTimestampIsSetWhenResponseIsPrepared() {
        var problem = ProblemDetail.forStatus(HttpStatus.BAD_REQUEST);
        problem.setProperty(ProblemDetailProperties.TIMESTAMP, Instant.EPOCH);
        Instant before = Instant.now();

        ApiProblemDetails.update(problem, HttpStatus.BAD_REQUEST);

        assertFalse(
                ((Instant) problem.getProperties().get(ProblemDetailProperties.TIMESTAMP))
                        .isBefore(before));
    }

    @Test
    void responsePreparationUsesTheStatusCatalog() {
        var handler = new ApiExceptionHandler(messages());
        var problem = ProblemDetail.forStatus(HttpStatus.UNPROCESSABLE_CONTENT);
        problem.setProperty(ProblemDetailProperties.CODE, "OLD_CODE");
        problem.setProperty(
                ProblemDetailProperties.VIOLATIONS, java.util.List.of("field violation"));
        var response =
                handler.createResponseEntity(
                        problem,
                        HttpHeaders.EMPTY,
                        HttpStatus.UNPROCESSABLE_CONTENT,
                        new ServletWebRequest(new MockHttpServletRequest()));

        var result = (ProblemDetail) response.getBody();
        assertEquals("VALIDATION_ERROR", result.getProperties().get(ProblemDetailProperties.CODE));
        assertEquals("One or more fields failed validation.", result.getDetail());
        assertEquals(
                java.util.List.of("field violation"),
                result.getProperties().get(ProblemDetailProperties.VIOLATIONS));
    }

    @Test
    void resolvesErrorMessagesFromTheRequestedLanguage() throws Exception {
        var result =
                mvc.perform(get("/test/errors/400").locale(java.util.Locale.FRENCH))
                        .andReturn()
                        .getResponse();
        var body =
                json.readTree(result.getContentAsString(java.nio.charset.StandardCharsets.UTF_8));
        assertEquals("Requête incorrecte", body.get("title").asString());
        assertEquals("La requête est incorrecte.", body.get("detail").asString());
    }

    @Test
    void turkishErrorsUseTheRequestedLanguage() throws Exception {
        for (var expected :
                java.util.List.of(
                        new Expected(
                                401,
                                "UNAUTHORIZED",
                                "Kimlik Doğrulaması Gerekli",
                                "Kimlik doğrulaması gerekiyor."),
                        new Expected(
                                403, "FORBIDDEN", "Erişim Yasak", "Bu kaynağa erişim izniniz yok."),
                        new Expected(404, "NOT_FOUND", "Bulunamadı", "İstenen kaynak bulunamadı."),
                        new Expected(
                                422,
                                "VALIDATION_ERROR",
                                "İşlenemeyen İçerik",
                                "Bir veya daha fazla alan doğrulamadan geçemedi."),
                        new Expected(
                                500,
                                "INTERNAL_ERROR",
                                "İç Sunucu Hatası",
                                "İstek tamamlanamadı."))) {
            var response =
                    mvc.perform(
                                    get("/test/errors/{status}", expected.status())
                                            .header("Accept-Language", "tr-TR,tr;q=0.9,en;q=0.5"))
                            .andReturn()
                            .getResponse();
            var body =
                    json.readTree(
                            response.getContentAsString(java.nio.charset.StandardCharsets.UTF_8));
            assertEquals(expected.status(), response.getStatus());
            assertEquals(expected.code(), body.get("code").asString());
            assertEquals(expected.title(), body.get("title").asString());
            assertEquals(expected.detail(), body.get("detail").asString());
        }
    }

    @Test
    void frameworkErrorsHaveTheSharedWireContract() throws Exception {
        for (String row : Files.readAllLines(Path.of("../../tests/error-statuses.tsv"))) {
            String[] columns = row.split("\\t", -1);
            var expected =
                    new Expected(Integer.parseInt(columns[0]), columns[1], columns[2], columns[3]);
            assertProblem(
                    mvc.perform(get("/test/errors/{status}", expected.status())).andReturn(),
                    expected);
        }
    }

    @Test
    void actualMediaAndMethodErrorsUseProblemDetails() throws Exception {
        var unsupported =
                new Expected(
                        415,
                        "UNSUPPORTED_MEDIA_TYPE",
                        "Unsupported Media Type",
                        "The request media type is not supported.");
        assertProblem(
                mvc.perform(post("/test/json").contentType(MediaType.TEXT_PLAIN).content("hello"))
                        .andReturn(),
                unsupported);
        var unacceptable =
                new Expected(
                        406,
                        "NOT_ACCEPTABLE",
                        "Not Acceptable",
                        "The requested response media type is not acceptable.");
        assertProblem(
                mvc.perform(
                                post("/test/json")
                                        .contentType(MediaType.APPLICATION_JSON)
                                        .accept(MediaType.APPLICATION_XML)
                                        .content("{}"))
                        .andReturn(),
                unacceptable);
        var method =
                new Expected(
                        405,
                        "METHOD_NOT_ALLOWED",
                        "Method Not Allowed",
                        "The HTTP method is not allowed for this resource.");
        MvcResult result = mvc.perform(put("/test/json")).andReturn();
        assertProblem(result, method);
        assertTrue(result.getResponse().getHeader("Allow").contains("POST"));
    }

    @Test
    void optionsAdvertisesMappedMethods() throws Exception {
        var response = mvc.perform(options("/test/json")).andReturn().getResponse();
        assertEquals(200, response.getStatus());
        assertTrue(response.getHeader("Allow").contains("POST"));
        assertTrue(response.getHeader("Allow").contains("OPTIONS"));
    }

    @Test
    void securityEntryPointPreservesBearerChallenge() throws Exception {
        boolean[] delegated = {false};
        var localeResolver = new org.springframework.web.servlet.i18n.AcceptHeaderLocaleResolver();
        localeResolver.setSupportedLocales(
                java.util.List.of(java.util.Locale.ENGLISH, java.util.Locale.forLanguageTag("tr")));
        localeResolver.setDefaultLocale(java.util.Locale.ENGLISH);
        var security =
                new SecurityProblemSupport(
                        (request, response, handler, error) -> {
                            delegated[0] = true;
                            assertEquals(
                                    "tr",
                                    org.springframework.context.i18n.LocaleContextHolder.getLocale()
                                            .getLanguage());
                            return new ModelAndView();
                        },
                        localeResolver);
        var response = new MockHttpServletResponse();
        var request = new MockHttpServletRequest();
        request.addHeader("Accept-Language", "fr, tr;q=0.8, en;q=0.5");
        security.commence(
                request, response, new InsufficientAuthenticationException("Missing bearer token"));
        assertTrue(delegated[0]);
        assertTrue(response.getHeader("WWW-Authenticate").startsWith("Bearer"));
        assertEquals(401, response.getStatus());
    }

    private void assertProblem(MvcResult result, Expected expected) throws Exception {
        assertEquals(expected.status(), result.getResponse().getStatus());
        assertTrue(result.getResponse().getContentType().startsWith("application/problem+json"));
        JsonNode body = json.readTree(result.getResponse().getContentAsString());
        assertEquals("about:blank", body.get("type").asString());
        assertTrue(result.getResponse().getHeaders("Vary").contains("Accept-Language"));
        assertEquals(expected.status(), body.get("status").asInt());
        assertEquals(expected.code(), body.get("code").asString());
        assertEquals(expected.title(), body.get("title").asString());
        assertEquals(expected.detail(), body.get("detail").asString());
        assertNotNull(Instant.parse(body.get("timestamp").asString()));
    }

    @RestController
    static class ErrorController {
        @GetMapping("/test/errors/{status}")
        void error(@PathVariable int status) {
            throw new ErrorResponseException(HttpStatusCode.valueOf(status));
        }

        @PostMapping(
                value = "/test/json",
                consumes = MediaType.APPLICATION_JSON_VALUE,
                produces = MediaType.APPLICATION_JSON_VALUE)
        String json(@RequestBody String body) {
            return body;
        }
    }
}
