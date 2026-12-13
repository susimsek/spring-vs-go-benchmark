package io.github.susimsek.todo.config;

import static org.junit.jupiter.api.Assertions.assertEquals;

import java.util.Locale;
import org.junit.jupiter.api.Test;
import org.springframework.mock.web.MockHttpServletRequest;

class LocaleConfigTest {
    @Test
    void negotiatesSupportedLanguagesAndFallsBackToEnglish() {
        var resolver = new LocaleConfig().localeResolver();
        for (var test :
                new String[][] {
                    {"", "en"},
                    {"fr", "en"},
                    {"tr-TR,tr;q=0.9,en;q=0.5", "tr"},
                    {"fr, tr;q=0.8, en;q=0.5", "tr"},
                    {"en-US,en;q=0.9,tr;q=0.5", "en"}
                }) {
            var request = new MockHttpServletRequest();
            if (!test[0].isEmpty()) {
                request.addHeader("Accept-Language", test[0]);
            }
            assertEquals(Locale.forLanguageTag(test[1]), resolver.resolveLocale(request), test[0]);
        }
    }
}
