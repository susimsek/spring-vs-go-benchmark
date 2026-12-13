package io.github.susimsek.todo.controller;

import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verifyNoInteractions;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.patch;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import io.github.susimsek.todo.exception.ApiExceptionHandler;
import io.github.susimsek.todo.service.TodoService;
import org.junit.jupiter.api.Test;
import org.springframework.context.support.ResourceBundleMessageSource;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.setup.MockMvcBuilders;

class TodoMediaNegotiationTest {

    @Test
    void unacceptableResponseTypeIsRejectedBeforeServiceInvocation() throws Exception {
        var service = mock(TodoService.class);
        var messages = new ResourceBundleMessageSource();
        messages.setBasename("i18n/messages");
        var mvc =
                MockMvcBuilders.standaloneSetup(new TodoController(service, messages))
                        .setControllerAdvice(new ApiExceptionHandler(messages))
                        .build();

        mvc.perform(get("/api/todos").accept(MediaType.APPLICATION_XML))
                .andExpect(status().isNotAcceptable());
        mvc.perform(get("/api/todos/1").accept(MediaType.APPLICATION_XML))
                .andExpect(status().isNotAcceptable());
        mvc.perform(
                        post("/api/todos")
                                .contentType(MediaType.APPLICATION_JSON)
                                .accept(MediaType.APPLICATION_XML)
                                .content("{\"title\":\"task\"}"))
                .andExpect(status().isNotAcceptable());
        mvc.perform(
                        patch("/api/todos/1")
                                .contentType("application/json")
                                .accept(MediaType.APPLICATION_XML)
                                .content("{\"title\":\"changed\"}"))
                .andExpect(status().isNotAcceptable());

        verifyNoInteractions(service);
    }

    @Test
    void paginationLimitsApplyToTodoAndAdminHttpEndpoints() throws Exception {
        var messages = new ResourceBundleMessageSource();
        messages.setBasename("i18n/messages");
        messages.setDefaultEncoding("UTF-8");
        var validator =
                new org.springframework.validation.beanvalidation.LocalValidatorFactoryBean();
        validator.setValidationMessageSource(messages);
        validator.afterPropertiesSet();
        var todos = mock(TodoService.class);
        var users = mock(io.github.susimsek.todo.service.UserService.class);
        org.mockito.Mockito.when(users.findUsers(org.mockito.ArgumentMatchers.any()))
                .thenReturn(org.springframework.data.domain.Page.empty());
        var mvc =
                MockMvcBuilders.standaloneSetup(
                                new TodoController(todos, messages), new AdminUserController(users))
                        .setValidator(validator)
                        .setCustomArgumentResolvers(
                                new org.springframework.security.web.method.annotation
                                        .AuthenticationPrincipalArgumentResolver())
                        .setControllerAdvice(new ApiExceptionHandler(messages))
                        .build();
        for (String path : java.util.List.of("/api/todos", "/api/admin/users")) {
            var response =
                    mvc.perform(
                                    get(path)
                                            .param("page", "1000")
                                            .param("size", "100")
                                            .header("Accept-Language", "tr"))
                            .andExpect(status().isUnprocessableContent())
                            .andReturn()
                            .getResponse();
            var body =
                    tools.jackson.databind.json.JsonMapper.builder()
                            .build()
                            .readTree(
                                    response.getContentAsString(
                                            java.nio.charset.StandardCharsets.UTF_8));
            org.junit.jupiter.api.Assertions.assertEquals(
                    "Bu alan 0 ile 999 arasında bir tam sayı olmalıdır.",
                    body.get("violations").get(0).get("message").asString());
        }
        org.mockito.Mockito.when(
                        todos.findPage(
                                org.mockito.ArgumentMatchers.any(),
                                org.mockito.ArgumentMatchers.any(),
                                org.mockito.ArgumentMatchers.isNull()))
                .thenReturn(org.springframework.data.domain.Page.empty());
        var jwt =
                org.springframework.security.oauth2.jwt.Jwt.withTokenValue("test")
                        .header("alg", "HS256")
                        .subject("6c401134-2f24-4c4c-80c3-d2e6f2efc601")
                        .build();
        var context =
                org.springframework.security.core.context.SecurityContextHolder
                        .createEmptyContext();
        context.setAuthentication(
                new org.springframework.security.oauth2.server.resource.authentication
                        .JwtAuthenticationToken(jwt));
        org.springframework.security.core.context.SecurityContextHolder.setContext(context);
        try {
            for (String path : java.util.List.of("/api/todos", "/api/admin/users")) {
                for (String page : java.util.List.of("0", "999")) {
                    mvc.perform(get(path).param("page", page).param("size", "100"))
                            .andExpect(status().isOk());
                }
                mvc.perform(get(path).param("size", "101"))
                        .andExpect(status().isUnprocessableContent());
            }
        } finally {
            org.springframework.security.core.context.SecurityContextHolder.clearContext();
        }
    }
}
