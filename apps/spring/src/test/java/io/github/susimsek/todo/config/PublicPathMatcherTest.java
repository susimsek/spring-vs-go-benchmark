package io.github.susimsek.todo.config;

import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.security.web.servlet.util.matcher.PathPatternRequestMatcher;

class PublicPathMatcherTest {
    @Test
    void wildcardMatchersIncludeRootAndNestedPaths() {
        for (String root : new String[] {"/actuator/health", "/v3/api-docs"}) {
            var matcher = PathPatternRequestMatcher.withDefaults().matcher(root + "/**");
            assertTrue(matcher.matches(new MockHttpServletRequest("GET", root)), root);
            assertTrue(matcher.matches(new MockHttpServletRequest("GET", root + "/nested")), root);
        }
    }
}
