package io.github.susimsek.todo.controller;

import io.github.susimsek.todo.dto.UserSummary;
import io.github.susimsek.todo.service.UserService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.responses.ApiResponses;
import io.swagger.v3.oas.annotations.security.SecurityRequirement;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.PositiveOrZero;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.web.PagedModel;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/admin/users")
@RequiredArgsConstructor
@Tag(name = "Administration", description = "Administrative operations.")
@SecurityRequirement(name = "bearerAuth")
public class AdminUserController {

    private final UserService users;

    @GetMapping(produces = "application/json")
    @Operation(
            operationId = "listUsers",
            summary = "List users",
            description = "Returns a zero-based page of users ordered by ID. Requires ROLE_ADMIN.")
    @ApiResponses({
        @ApiResponse(responseCode = "200", description = "User accounts."),
        @ApiResponse(responseCode = "401", ref = "#/components/responses/Unauthorized"),
        @ApiResponse(responseCode = "403", ref = "#/components/responses/Forbidden"),
        @ApiResponse(
                responseCode = "422",
                description = "Invalid pagination parameters.",
                content =
                        @io.swagger.v3.oas.annotations.media.Content(
                                mediaType = "application/problem+json",
                                schema =
                                        @io.swagger.v3.oas.annotations.media.Schema(
                                                implementation =
                                                        io.github.susimsek.todo.dto.ProblemDetails
                                                                .class))),
    })
    public PagedModel<UserSummary> list(
            @RequestParam(defaultValue = "0")
                    @PositiveOrZero(message = "{validation.page}")
                    @Max(value = 999, message = "{validation.page}")
                    int page,
            @RequestParam(defaultValue = "20")
                    @Min(value = 1, message = "{validation.size}")
                    @Max(value = 100, message = "{validation.size}")
                    int size) {
        return new PagedModel<>(users.findUsers(PageRequest.of(page, size)));
    }
}
