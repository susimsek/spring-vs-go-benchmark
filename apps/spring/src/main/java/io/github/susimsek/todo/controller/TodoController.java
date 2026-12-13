package io.github.susimsek.todo.controller;

import io.github.susimsek.todo.dto.CreateTodoRequest;
import io.github.susimsek.todo.dto.PatchTodoRequest;
import io.github.susimsek.todo.dto.ProblemDetails;
import io.github.susimsek.todo.dto.TodoResponse;
import io.github.susimsek.todo.dto.UpdateTodoRequest;
import io.github.susimsek.todo.exception.ApiException;
import io.github.susimsek.todo.service.TodoService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.Parameter;
import io.swagger.v3.oas.annotations.enums.ParameterIn;
import io.swagger.v3.oas.annotations.media.Content;
import io.swagger.v3.oas.annotations.media.ExampleObject;
import io.swagger.v3.oas.annotations.media.Schema;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.responses.ApiResponses;
import io.swagger.v3.oas.annotations.security.SecurityRequirement;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.Positive;
import jakarta.validation.constraints.PositiveOrZero;
import java.net.URI;
import java.util.UUID;
import lombok.RequiredArgsConstructor;
import org.springframework.context.MessageSource;
import org.springframework.context.i18n.LocaleContextHolder;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.data.domain.Sort;
import org.springframework.data.web.PagedModel;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequiredArgsConstructor
@RequestMapping("/api/todos")
@Tag(name = "Todos", description = "Create and manage todos owned by the authenticated user.")
@SecurityRequirement(name = "bearerAuth")
@ApiResponses({
    @ApiResponse(responseCode = "401", ref = "#/components/responses/Unauthorized"),
})
public class TodoController {

    private final TodoService todoService;
    private final MessageSource messageSource;

    @Operation(
            operationId = "listTodos",
            summary = "List todos",
            description =
                    "Returns the authenticated user's todos, ordered by creation time and ID in"
                            + " descending order. Use completed to filter by completion state.")
    @ApiResponses({
        @ApiResponse(responseCode = "200", description = "Page of todos with pagination metadata."),
        @ApiResponse(
                responseCode = "422",
                description = "A pagination or filter parameter violates a request constraint.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_PROBLEM_JSON_VALUE,
                                schema = @Schema(implementation = ProblemDetails.class),
                                examples =
                                        @ExampleObject(
                                                name = "validationError",
                                                ref = "#/components/examples/PageValidation"))),
    })
    @GetMapping(produces = MediaType.APPLICATION_JSON_VALUE)
    public PagedModel<TodoResponse> list(
            @AuthenticationPrincipal Jwt jwt,
            @Parameter(
                            description = "Zero-based page index, at most 999.",
                            schema =
                                    @Schema(
                                            defaultValue = "0",
                                            minimum = "0",
                                            maximum = "999",
                                            example = "0"))
                    @PositiveOrZero(message = "{validation.page}")
                    @Max(value = 999, message = "{validation.page}")
                    @RequestParam(defaultValue = "0")
                    int page,
            @Parameter(
                            description = "Maximum number of todos in the page.",
                            schema =
                                    @Schema(
                                            defaultValue = "20",
                                            minimum = "1",
                                            maximum = "100",
                                            example = "20"))
                    @Min(value = 1, message = "{validation.size}")
                    @Max(value = 100, message = "{validation.size}")
                    @RequestParam(defaultValue = "20")
                    int size,
            @Parameter(
                            description =
                                    "Optional completion filter. Use true or false; omit or leave"
                                            + " empty to include both states.",
                            schema = @Schema(example = "false"))
                    @RequestParam(required = false)
                    Boolean completed) {
        Pageable pageable =
                PageRequest.of(
                        page, size, Sort.by(Sort.Order.desc("createdAt"), Sort.Order.desc("id")));
        return new PagedModel<>(todoService.findPage(userId(jwt), pageable, completed));
    }

    @Operation(
            operationId = "createTodo",
            summary = "Create a todo",
            description =
                    "Creates a todo for the authenticated user. The title is trimmed; completed"
                            + " defaults to false when omitted or null.")
    @ApiResponses({
        @ApiResponse(responseCode = "400", ref = "#/components/responses/BadRequest"),
        @ApiResponse(
                responseCode = "201",
                description = "Todo created.",
                headers =
                        @io.swagger.v3.oas.annotations.headers.Header(
                                name = "Location",
                                description = "URI of the created todo.",
                                schema = @Schema(type = "string", format = "uri-reference")),
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_JSON_VALUE,
                                schema = @Schema(implementation = TodoResponse.class))),
        @ApiResponse(
                responseCode = "422",
                description =
                        "The request body is well-formed but one or more todo fields fail"
                                + " validation.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_PROBLEM_JSON_VALUE,
                                schema = @Schema(implementation = ProblemDetails.class),
                                examples =
                                        @ExampleObject(
                                                name = "validationError",
                                                ref =
                                                        "#/components/examples/CreateTitleValidation"))),
    })
    @PostMapping(
            consumes = MediaType.APPLICATION_JSON_VALUE,
            produces = MediaType.APPLICATION_JSON_VALUE)
    public ResponseEntity<TodoResponse> create(
            @AuthenticationPrincipal Jwt jwt,
            @io.swagger.v3.oas.annotations.parameters.RequestBody(
                            required = true,
                            description = "Todo fields to create.",
                            content =
                                    @Content(
                                            mediaType = MediaType.APPLICATION_JSON_VALUE,
                                            schema =
                                                    @Schema(
                                                            implementation =
                                                                    CreateTodoRequest.class),
                                            examples =
                                                    @ExampleObject(
                                                            value =
                                                                    "{\"title\":\"Buy"
                                                                        + " groceries\",\"completed\":false}")))
                    @Valid
                    @RequestBody
                    CreateTodoRequest request) {
        TodoResponse todo = todoService.create(userId(jwt), request);
        return ResponseEntity.created(URI.create("/api/todos/" + todo.id())).body(todo);
    }

    @Operation(
            operationId = "getTodo",
            summary = "Get a todo",
            description = "Returns a todo owned by the authenticated user.")
    @ApiResponses({
        @ApiResponse(
                responseCode = "200",
                description = "Todo found.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_JSON_VALUE,
                                schema = @Schema(implementation = TodoResponse.class))),
        @ApiResponse(responseCode = "404", ref = "#/components/responses/TodoNotFound"),
        @ApiResponse(responseCode = "422", ref = "#/components/responses/TodoIdValidation"),
    })
    @GetMapping(value = "/{id}", produces = MediaType.APPLICATION_JSON_VALUE)
    public TodoResponse get(
            @AuthenticationPrincipal Jwt jwt,
            @Parameter(
                            name = "id",
                            in = ParameterIn.PATH,
                            description = "Positive ID of a todo owned by the authenticated user.",
                            required = true,
                            schema =
                                    @Schema(
                                            type = "integer",
                                            format = "int64",
                                            minimum = "1",
                                            example = "1"))
                    @Positive(message = "{validation.id}")
                    @PathVariable
                    long id) {
        return todoService.findById(userId(jwt), id);
    }

    @Operation(
            operationId = "updateTodo",
            summary = "Replace a todo",
            description =
                    "Replaces the title and completion state of a todo owned by the authenticated"
                            + " user. Both fields are required.")
    @ApiResponses({
        @ApiResponse(responseCode = "200", description = "Todo updated."),
        @ApiResponse(responseCode = "400", ref = "#/components/responses/BadRequest"),
        @ApiResponse(responseCode = "404", ref = "#/components/responses/TodoNotFound"),
        @ApiResponse(
                responseCode = "422",
                description = "A request field failed validation.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_PROBLEM_JSON_VALUE,
                                schema = @Schema(implementation = ProblemDetails.class)))
    })
    @PutMapping(
            value = "/{id}",
            consumes = MediaType.APPLICATION_JSON_VALUE,
            produces = MediaType.APPLICATION_JSON_VALUE)
    public TodoResponse update(
            @AuthenticationPrincipal Jwt jwt,
            @Positive(message = "{validation.id}") @PathVariable long id,
            @Valid @RequestBody UpdateTodoRequest request) {
        return todoService.update(userId(jwt), id, request);
    }

    @Operation(
            operationId = "patchTodo",
            summary = "Update a todo",
            description =
                    "Updates supplied fields of a todo owned by the authenticated user. Omitted or"
                            + " null fields remain unchanged; an empty update is rejected.")
    @ApiResponses({
        @ApiResponse(responseCode = "400", ref = "#/components/responses/BadRequest"),
        @ApiResponse(
                responseCode = "200",
                description = "Todo updated and returned.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_JSON_VALUE,
                                schema = @Schema(implementation = TodoResponse.class))),
        @ApiResponse(responseCode = "404", ref = "#/components/responses/TodoNotFound"),
        @ApiResponse(
                responseCode = "422",
                description = "The patch body is well-formed but invalid or empty.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_PROBLEM_JSON_VALUE,
                                schema = @Schema(implementation = ProblemDetails.class),
                                examples =
                                        @ExampleObject(
                                                name = "validationError",
                                                ref =
                                                        "#/components/examples/PatchTitleValidation"))),
    })
    @PatchMapping(
            value = "/{id}",
            consumes = "application/json",
            produces = MediaType.APPLICATION_JSON_VALUE)
    public TodoResponse patch(
            @AuthenticationPrincipal Jwt jwt,
            @Parameter(
                            name = "id",
                            in = ParameterIn.PATH,
                            description = "Positive ID of a todo owned by the authenticated user.",
                            required = true,
                            schema =
                                    @Schema(
                                            type = "integer",
                                            format = "int64",
                                            minimum = "1",
                                            example = "1"))
                    @Positive(message = "{validation.id}")
                    @PathVariable
                    long id,
            @io.swagger.v3.oas.annotations.parameters.RequestBody(
                            required = true,
                            description =
                                    "Partial update with at least one non-null field; null fields"
                                            + " stay unchanged.",
                            content =
                                    @Content(
                                            mediaType = "application/json",
                                            schema =
                                                    @Schema(
                                                            implementation =
                                                                    PatchTodoRequest.class),
                                            examples = {
                                                @ExampleObject(
                                                        name = "markCompleted",
                                                        value = "{\"completed\":true}"),
                                                @ExampleObject(
                                                        name = "rename",
                                                        value = "{\"title\":\"Buy groceries\"}")
                                            }))
                    @Valid
                    @RequestBody
                    PatchTodoRequest patch) {
        if (patch.title() == null && patch.completed() == null) {
            throw ApiException.validation(
                    "request",
                    messageSource.getMessage(
                            "validation.request.patch", null, LocaleContextHolder.getLocale()));
        }

        return todoService.patch(userId(jwt), id, patch);
    }

    @Operation(
            operationId = "deleteTodo",
            summary = "Delete a todo",
            description = "Deletes a todo owned by the authenticated user.")
    @ApiResponses({
        @ApiResponse(responseCode = "204", description = "Todo deleted."),
        @ApiResponse(responseCode = "404", ref = "#/components/responses/TodoNotFound"),
        @ApiResponse(responseCode = "422", ref = "#/components/responses/TodoIdValidation"),
    })
    @DeleteMapping("/{id}")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    public void delete(
            @AuthenticationPrincipal Jwt jwt,
            @Parameter(
                            name = "id",
                            in = ParameterIn.PATH,
                            description = "Positive ID of a todo owned by the authenticated user.",
                            required = true,
                            schema =
                                    @Schema(
                                            type = "integer",
                                            format = "int64",
                                            minimum = "1",
                                            example = "1"))
                    @Positive(message = "{validation.id}")
                    @PathVariable
                    long id) {
        todoService.delete(userId(jwt), id);
    }

    private static UUID userId(Jwt jwt) {
        return UUID.fromString(jwt.getSubject());
    }
}
