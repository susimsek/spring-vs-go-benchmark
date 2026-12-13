package io.github.susimsek.todo.entity;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import lombok.Getter;
import lombok.Setter;

@Entity
@Table(name = "authority")
@Getter
@Setter
public class Authority {

    @Id
    @Column(name = "name", nullable = false, length = 50)
    private String name;

    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        return other instanceof Authority authority
                && getName() != null
                && getName().equals(authority.getName());
    }

    @Override
    public int hashCode() {
        return java.util.Objects.hashCode(getName());
    }
}
