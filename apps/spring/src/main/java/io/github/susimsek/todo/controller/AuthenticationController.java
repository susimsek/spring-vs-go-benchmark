package io.github.susimsek.todo.controller;

import io.github.susimsek.todo.dto.LoginRequest;
import io.github.susimsek.todo.dto.LoginResponse;
import io.github.susimsek.todo.dto.ProblemDetails;
import io.github.susimsek.todo.dto.RefreshRequest;
import io.github.susimsek.todo.service.AuthenticationService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.media.Content;
import io.swagger.v3.oas.annotations.media.ExampleObject;
import io.swagger.v3.oas.annotations.media.Schema;
import io.swagger.v3.oas.annotations.responses.ApiResponse;
import io.swagger.v3.oas.annotations.responses.ApiResponses;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.CacheControl;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequiredArgsConstructor
@RequestMapping("/api/auth")
@Tag(name = "Authentication", description = "Authenticate a user and issue an access token.")
public class AuthenticationController {

    private final AuthenticationService authenticationService;

    @Operation(
            operationId = "login",
            summary = "Log in",
            description = "Authenticates a user and returns an access token and a refresh token.")
    @ApiResponses({
        @ApiResponse(
                responseCode = "200",
                description = "Credentials verified; bearer token issued.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_JSON_VALUE,
                                schema = @Schema(implementation = LoginResponse.class))),
        @ApiResponse(responseCode = "400", ref = "#/components/responses/BadRequest"),
        @ApiResponse(responseCode = "401", ref = "#/components/responses/InvalidCredentials"),
        @ApiResponse(
                responseCode = "422",
                description =
                        "The request is well-formed but one or more credential fields fail"
                                + " validation.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_PROBLEM_JSON_VALUE,
                                schema = @Schema(implementation = ProblemDetails.class),
                                examples =
                                        @ExampleObject(
                                                name = "validationError",
                                                summary = "A field value fails validation",
                                                value =
                                                        "{\"type\":\"about:blank\",\"title\":\"Unprocessable"
                                                            + " Content\",\"status\":422,\"detail\":\"One"
                                                            + " or more fields failed"
                                                            + " validation.\",\"code\":\"VALIDATION_ERROR\",\"timestamp\":\"2026-12-10T18:30:00Z\",\"violations\":[{\"field\":\"username\",\"code\":\"REQUIRED\",\"message\":\"This"
                                                            + " field is required.\"}]}"))),
    })
    @PostMapping(
            value = "/login",
            consumes = MediaType.APPLICATION_JSON_VALUE,
            produces = MediaType.APPLICATION_JSON_VALUE)
    public ResponseEntity<LoginResponse> login(
            @io.swagger.v3.oas.annotations.parameters.RequestBody(
                            required = true,
                            description = "Credentials for a user account.",
                            content =
                                    @Content(
                                            mediaType = MediaType.APPLICATION_JSON_VALUE,
                                            schema = @Schema(implementation = LoginRequest.class),
                                            examples =
                                                    @ExampleObject(
                                                            value =
                                                                    "{\"username\":\"jane.doe\",\"password\":\"example-password\"}")))
                    @Valid
                    @RequestBody
                    LoginRequest request) {
        return ResponseEntity.ok()
                .cacheControl(CacheControl.noStore())
                .body(authenticationService.login(request));
    }

    @Operation(
            operationId = "refreshToken",
            summary = "Refresh tokens",
            description =
                    "Issues a new access token and refresh token. The previous refresh token is"
                            + " invalidated.")
    @ApiResponses({
        @ApiResponse(responseCode = "200", description = "New access and refresh tokens issued."),
        @ApiResponse(responseCode = "400", ref = "#/components/responses/BadRequest"),
        @ApiResponse(
                responseCode = "401",
                description = "Refresh token is expired, revoked, already used or invalid.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_PROBLEM_JSON_VALUE,
                                schema = @Schema(implementation = ProblemDetails.class))),
        @ApiResponse(
                responseCode = "422",
                description = "Refresh token input is invalid.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_PROBLEM_JSON_VALUE,
                                schema = @Schema(implementation = ProblemDetails.class))),
    })
    @PostMapping(
            value = "/refresh",
            consumes = MediaType.APPLICATION_JSON_VALUE,
            produces = MediaType.APPLICATION_JSON_VALUE)
    public ResponseEntity<LoginResponse> refresh(@Valid @RequestBody RefreshRequest request) {
        return ResponseEntity.ok()
                .cacheControl(CacheControl.noStore())
                .body(authenticationService.refresh(request));
    }

    @Operation(
            operationId = "logout",
            summary = "Log out",
            description =
                    "Revokes the refresh token. Issued access tokens remain valid until expiry."
                            + " Unknown or already revoked tokens are accepted.")
    @ApiResponses({
        @ApiResponse(
                responseCode = "204",
                description = "Refresh token revoked or already invalid."),
        @ApiResponse(responseCode = "400", ref = "#/components/responses/BadRequest"),
        @ApiResponse(
                responseCode = "422",
                description = "Refresh token input is invalid.",
                content =
                        @Content(
                                mediaType = MediaType.APPLICATION_PROBLEM_JSON_VALUE,
                                schema = @Schema(implementation = ProblemDetails.class))),
    })
    @PostMapping(value = "/logout", consumes = MediaType.APPLICATION_JSON_VALUE)
    public ResponseEntity<Void> logout(@Valid @RequestBody RefreshRequest request) {
        authenticationService.logout(request);
        return ResponseEntity.noContent().cacheControl(CacheControl.noStore()).build();
    }
}
