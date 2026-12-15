package io.github.susimsek.todo.config;

import static org.junit.jupiter.api.Assertions.assertEquals;

import io.github.susimsek.todo.controller.TodoController;
import io.swagger.v3.oas.models.Components;
import io.swagger.v3.oas.models.OpenAPI;
import io.swagger.v3.oas.models.Operation;
import io.swagger.v3.oas.models.PathItem;
import io.swagger.v3.oas.models.Paths;
import io.swagger.v3.oas.models.media.IntegerSchema;
import io.swagger.v3.oas.models.media.ObjectSchema;
import io.swagger.v3.oas.models.media.StringSchema;
import io.swagger.v3.oas.models.responses.ApiResponse;
import io.swagger.v3.oas.models.responses.ApiResponses;
import java.math.BigDecimal;
import java.util.Arrays;
import java.util.LinkedHashMap;
import java.util.Set;
import java.util.stream.Collectors;
import org.junit.jupiter.api.Test;
import org.springdoc.core.service.GenericResponseService;

class OpenApiConfigTest {
    @Test
    void customizerAllowsUnrelatedSchemasAndMissingResponses() {
        var operation = new Operation();
        var api =
                new OpenAPI()
                        .paths(new Paths().addPathItem("/other", new PathItem().get(operation)))
                        .components(new Components().schemas(new LinkedHashMap<>()));
        new OpenApiConfig().requestSchemas().customise(api);
        assertEquals(
                "#/components/responses/Problem",
                operation.getResponses().get("default").get$ref());
        assertEquals(
                "#/components/parameters/AcceptLanguage",
                operation.getParameters().getFirst().get$ref());
    }

    @Test
    void springdocReadsRepeatedMethodAndControllerResponses() {
        var list =
                Arrays.stream(TodoController.class.getDeclaredMethods())
                        .filter(method -> method.getName().equals("list"))
                        .findFirst()
                        .orElseThrow();
        var responses = new GenericResponseService(null, null, null).getApiResponses(list);
        assertEquals(
                Set.of("200", "401", "422"),
                responses.stream()
                        .map(response -> response.responseCode())
                        .collect(Collectors.toSet()));
    }

    @Test
    void todoIdValidationResponseUsesSharedExample() {
        var response =
                new OpenApiConfig()
                        .openApi()
                        .getComponents()
                        .getResponses()
                        .get("TodoIdValidation");
        assertEquals("The todo ID must be positive.", response.getDescription());
        var content = response.getContent().get("application/problem+json");
        assertEquals("#/components/schemas/ProblemDetails", content.getSchema().get$ref());
        assertEquals(
                "#/components/examples/TodoIdValidation",
                content.getExamples().get("validationError").get$ref());
    }

    @Test
    void customizesEveryOperationAndPageMetadata() {
        var page = new ObjectSchema();
        for (String name : new String[] {"size", "number", "totalElements", "totalPages"}) {
            page.addProperty(name, new IntegerSchema());
        }
        var get = new Operation();
        var post = new Operation();
        var login = new ObjectSchema();
        login.addProperty("password", new StringSchema().minLength(0));
        var customDefault = new ApiResponse().description("Custom response");
        post.setResponses(
                new ApiResponses()
                        .addApiResponse("default", customDefault)
                        .addApiResponse("200", new ApiResponse()));
        var api =
                new OpenAPI()
                        .paths(
                                new Paths()
                                        .addPathItem("/todos", new PathItem().get(get).post(post)))
                        .components(
                                new Components()
                                        .addSchemas("PageMetadata", page)
                                        .addSchemas("LoginRequest", login));

        new OpenApiConfig().requestSchemas().customise(api);

        for (var operation : new Operation[] {get, post}) {
            assertEquals(
                    "#/components/parameters/AcceptLanguage",
                    operation.getParameters().getFirst().get$ref());
        }
        assertEquals("#/components/responses/Problem", get.getResponses().get("default").get$ref());
        assertEquals(customDefault, post.getResponses().get("default"));
        assertEquals("default", post.getResponses().keySet().stream().toList().getLast());
        assertEquals(BigDecimal.ONE, page.getProperties().get("size").getMinimum());
        assertEquals(BigDecimal.ZERO, page.getProperties().get("number").getMinimum());
        assertEquals(1, login.getProperties().get("password").getMinLength());
    }
}
