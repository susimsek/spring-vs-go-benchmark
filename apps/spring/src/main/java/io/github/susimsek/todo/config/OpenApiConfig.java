package io.github.susimsek.todo.config;

import io.github.susimsek.todo.dto.ApiViolationCode;
import io.swagger.v3.oas.models.Components;
import io.swagger.v3.oas.models.OpenAPI;
import io.swagger.v3.oas.models.Operation;
import io.swagger.v3.oas.models.examples.Example;
import io.swagger.v3.oas.models.info.Info;
import io.swagger.v3.oas.models.media.Content;
import io.swagger.v3.oas.models.media.MediaType;
import io.swagger.v3.oas.models.media.Schema;
import io.swagger.v3.oas.models.media.StringSchema;
import io.swagger.v3.oas.models.parameters.Parameter;
import io.swagger.v3.oas.models.responses.ApiResponse;
import io.swagger.v3.oas.models.responses.ApiResponses;
import io.swagger.v3.oas.models.security.SecurityScheme;
import io.swagger.v3.oas.models.servers.Server;
import java.math.BigDecimal;
import java.util.List;
import java.util.Map;
import org.springdoc.core.customizers.OpenApiCustomizer;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

@Configuration
public class OpenApiConfig {

    private static final String TITLE = "title";

    @Bean
    OpenAPI openApi() {
        return new OpenAPI()
                .info(
                        new Info()
                                .title("Todo API")
                                .version("1.0.0")
                                .description("Authentication and todo API."))
                .servers(
                        List.of(
                                new Server()
                                        .url("http://localhost:8080")
                                        .description("Local development server.")))
                .components(
                        apiComponents()
                                .addSecuritySchemes(
                                        "bearerAuth",
                                        new SecurityScheme()
                                                .type(SecurityScheme.Type.HTTP)
                                                .scheme("bearer")
                                                .bearerFormat("JWT")
                                                .description("HS256 bearer JWT.")));
    }

    private Components apiComponents() {
        return new Components()
                .addParameters(
                        "AcceptLanguage",
                        new Parameter()
                                .name("Accept-Language")
                                .in("header")
                                .description("Error message language; defaults to English.")
                                .required(false)
                                .schema(new StringSchema())
                                .example("en"))
                .addResponses("Problem", problemResponse("API error."))
                .addExamples(
                        "PageValidation",
                        validationExample(
                                "Invalid query parameter",
                                "page",
                                ApiViolationCode.INVALID_VALUE.name(),
                                "This field must be an integer between 0 and 999."))
                .addExamples(
                        "CreateTitleValidation",
                        validationExample(
                                "Invalid todo field", TITLE, "REQUIRED", "This field is required."))
                .addExamples(
                        "TodoIdValidation",
                        validationExample(
                                "Invalid todo ID",
                                "id",
                                ApiViolationCode.INVALID_VALUE.name(),
                                "This field must be a positive integer."))
                .addExamples(
                        "PatchTitleValidation",
                        validationExample(
                                "Invalid patch field",
                                TITLE,
                                ApiViolationCode.INVALID_VALUE.name(),
                                "This field is required."))
                .addResponses("BadRequest", problemResponse("Malformed request."))
                .addResponses("InvalidCredentials", problemResponse("Invalid credentials."))
                .addResponses("Unauthorized", problemResponse("Unauthorized."))
                .addResponses("Forbidden", problemResponse("Forbidden."))
                .addResponses("TodoNotFound", problemResponse("Todo not found."))
                .addResponses("TodoIdValidation", todoIdValidationResponse());
    }

    private ApiResponse todoIdValidationResponse() {
        ApiResponse response = problemResponse("Invalid todo ID.");
        response.getContent()
                .get("application/problem+json")
                .addExamples(
                        "validationError",
                        new Example().$ref("#/components/examples/TodoIdValidation"));
        return response;
    }

    private Example validationExample(String summary, String field, String code, String message) {
        return new Example()
                .summary(summary)
                .description("validationError")
                .value(
                        Map.of(
                                "type",
                                "about:blank",
                                TITLE,
                                "Unprocessable Content",
                                "status",
                                422,
                                "detail",
                                "One or more fields failed validation.",
                                "code",
                                "VALIDATION_ERROR",
                                "timestamp",
                                "2026-12-10T18:30:00Z",
                                "violations",
                                List.of(Map.of("field", field, "code", code, "message", message))));
    }

    private ApiResponse problemResponse(String description) {
        return new ApiResponse()
                .description(description)
                .content(
                        new Content()
                                .addMediaType(
                                        "application/problem+json",
                                        new MediaType()
                                                .schema(
                                                        new Schema<>()
                                                                .$ref(
                                                                        "#/components/schemas/ProblemDetails"))));
    }

    @Bean
    OpenApiCustomizer requestSchemas() {
        return openApi -> {
            for (var path : openApi.getPaths().values()) {
                for (var operation : path.readOperations()) {
                    customizeOperation(operation);
                }
            }
            customizeSchemas(openApi);
        };
    }

    private void customizeOperation(Operation operation) {
        operation.addParametersItem(new Parameter().$ref("#/components/parameters/AcceptLanguage"));
        var responses = operation.getResponses();
        if (responses == null) {
            responses = new ApiResponses();
            operation.setResponses(responses);
        }
        var defaultResponse = responses.remove("default");
        responses.addApiResponse(
                "default",
                defaultResponse != null
                        ? defaultResponse
                        : new ApiResponse().$ref("#/components/responses/Problem"));
    }

    private void customizeSchemas(OpenAPI openApi) {
        var schemas = openApi.getComponents().getSchemas();
        var login = schemas.get("LoginRequest");
        if (login != null) {
            ((Schema<?>) login.getProperties().get("password")).setMinLength(1);
        }
        var pageMetadata = schemas.get("PageMetadata");
        if (pageMetadata != null) {
            for (String name : List.of("size", "number", "totalElements", "totalPages")) {
                var property = (Schema<?>) pageMetadata.getProperties().get(name);
                property.setMinimum(name.equals("size") ? BigDecimal.ONE : BigDecimal.ZERO);
            }
        }
    }
}
