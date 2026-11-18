package kz.eventhub.event.mapper;

import kz.eventhub.category.mapper.CategoryMapper;
import kz.eventhub.city.mapper.CityMapper;
import kz.eventhub.event.Event;
import kz.eventhub.event.dto.EventResponse;
import kz.eventhub.event.dto.EventSummaryResponse;
import kz.eventhub.organization.mapper.OrganizationMapper;
import kz.eventhub.tag.mapper.TagMapper;
import kz.eventhub.event.dto.UpdateEventRequest;
import org.mapstruct.BeanMapping;
import org.mapstruct.Mapper;
import org.mapstruct.Mapping;
import org.mapstruct.MappingTarget;
import org.mapstruct.NullValuePropertyMappingStrategy;
import org.mapstruct.ReportingPolicy;

import java.util.List;

@Mapper(
        componentModel = "spring",
        uses = {CityMapper.class, OrganizationMapper.class, CategoryMapper.class, TagMapper.class},
        unmappedTargetPolicy = ReportingPolicy.IGNORE
)
public interface EventMapper {

    @Mapping(target = "createdById", source = "createdBy.id")
    EventResponse toResponse(Event event);

    @Mapping(target = "organizationName", source = "organization.name")
    @Mapping(target = "organizationId", source = "organization.id")
    EventSummaryResponse toSummaryResponse(Event event);

    List<EventSummaryResponse> toSummaryResponseList(List<Event> events);

    @BeanMapping(nullValuePropertyMappingStrategy = NullValuePropertyMappingStrategy.IGNORE)
    @Mapping(target = "id", ignore = true)
    @Mapping(target = "organization", ignore = true)
    @Mapping(target = "city", ignore = true)
    @Mapping(target = "categories", ignore = true)
    @Mapping(target = "tags", ignore = true)
    @Mapping(target = "createdBy", ignore = true)
    @Mapping(target = "createdAt", ignore = true)
    @Mapping(target = "updatedAt", ignore = true)
    @Mapping(target = "publishedAt", ignore = true)
    @Mapping(target = "rejectionReason", ignore = true)
    @Mapping(target = "price", ignore = true)
    @Mapping(target = "free", ignore = true)
    @Mapping(target = "publicationStatus", ignore = true)
    @Mapping(target = "eventStatus", ignore = true)
    @Mapping(target = "targetAudiences", ignore = true)
    void updateEventFromDto(UpdateEventRequest request, @MappingTarget Event event);
}
