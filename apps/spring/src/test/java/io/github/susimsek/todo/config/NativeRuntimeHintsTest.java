package io.github.susimsek.todo.config;

import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;
import org.springframework.aot.hint.RuntimeHints;
import org.springframework.aot.hint.predicate.RuntimeHintsPredicates;

class NativeRuntimeHintsTest {
    @Test
    void includesLocalizedMessagesInNativeImage() {
        var hints = new RuntimeHints();
        new NativeRuntimeHints().registerHints(hints, getClass().getClassLoader());
        assertTrue(
                RuntimeHintsPredicates.resource()
                        .forResource("i18n/messages.properties")
                        .test(hints));
        assertTrue(
                RuntimeHintsPredicates.resource()
                        .forResource("i18n/messages_tr.properties")
                        .test(hints));
    }
}
