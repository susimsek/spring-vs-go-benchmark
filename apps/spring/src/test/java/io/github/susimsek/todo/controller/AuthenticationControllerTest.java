package io.github.susimsek.todo.controller;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import io.github.susimsek.todo.dto.LoginRequest;
import io.github.susimsek.todo.dto.LoginResponse;
import io.github.susimsek.todo.dto.RefreshRequest;
import io.github.susimsek.todo.service.AuthenticationService;
import org.junit.jupiter.api.Test;
import org.springframework.http.HttpStatus;

class AuthenticationControllerTest {
    private final AuthenticationService service = mock(AuthenticationService.class);
    private final AuthenticationController controller = new AuthenticationController(service);

    @Test
    void loginAndRefreshReturnTokensWithoutCaching() {
        var login = new LoginRequest("user", "password");
        var refresh = new RefreshRequest("refresh");
        var tokens = new LoginResponse("Bearer", "access", 1800, "refresh");
        when(service.login(login)).thenReturn(tokens);
        when(service.refresh(refresh)).thenReturn(tokens);

        for (var response :
                java.util.List.of(controller.login(login), controller.refresh(refresh))) {
            assertEquals(HttpStatus.OK, response.getStatusCode());
            assertEquals("no-store", response.getHeaders().getCacheControl());
            assertEquals(tokens, response.getBody());
        }
    }

    @Test
    void logoutRevokesTokenAndReturnsNoContent() {
        var request = new RefreshRequest("refresh");
        var response = controller.logout(request);
        verify(service).logout(request);
        assertEquals(HttpStatus.NO_CONTENT, response.getStatusCode());
        assertEquals("no-store", response.getHeaders().getCacheControl());
    }
}
