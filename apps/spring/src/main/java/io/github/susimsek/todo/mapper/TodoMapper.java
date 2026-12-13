package io.github.susimsek.todo.mapper;

import io.github.susimsek.todo.dto.PatchTodoRequest;
import io.github.susimsek.todo.dto.TodoResponse;
import io.github.susimsek.todo.entity.Todo;
import org.mapstruct.BeanMapping;
import org.mapstruct.Mapper;
import org.mapstruct.Mapping;
import org.mapstruct.MappingConstants;
import org.mapstruct.MappingTarget;
import org.mapstruct.NullValuePropertyMappingStrategy;
import org.mapstruct.ReportingPolicy;

@Mapper(
        componentModel = MappingConstants.ComponentModel.SPRING,
        unmappedTargetPolicy = ReportingPolicy.ERROR)
public interface TodoMapper {

    TodoResponse toResponse(Todo entity);

    @BeanMapping(
            ignoreByDefault = true,
            nullValuePropertyMappingStrategy = NullValuePropertyMappingStrategy.IGNORE)
    @Mapping(target = "title", source = "title")
    @Mapping(target = "completed", source = "completed")
    void applyPatch(PatchTodoRequest request, @MappingTarget Todo entity);
}
