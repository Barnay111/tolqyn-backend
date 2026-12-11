package kz.eventhub.event.mapper;

import kz.eventhub.category.mapper.CategoryMapper;
import kz.eventhub.city.mapper.CityMapper;
import kz.eventhub.event.Event;
import kz.eventhub.event.EventFormat;
import kz.eventhub.organization.mapper.OrganizationMapper;
import kz.eventhub.tag.mapper.TagMapper;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.ValueSource;
import org.mapstruct.factory.Mappers;
import org.springframework.test.util.ReflectionTestUtils;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.UUID;

import static org.junit.jupiter.api.Assertions.assertEquals;

class EventMapperTest {

    private EventMapper mapper;

    @BeforeEach
    void setUp() {
        mapper = Mappers.getMapper(EventMapper.class);
        ReflectionTestUtils.setField(mapper, "cityMapper", Mappers.getMapper(CityMapper.class));
        ReflectionTestUtils.setField(mapper, "organizationMapper", Mappers.getMapper(OrganizationMapper.class));
        ReflectionTestUtils.setField(mapper, "categoryMapper", Mappers.getMapper(CategoryMapper.class));
        ReflectionTestUtils.setField(mapper, "tagMapper", Mappers.getMapper(TagMapper.class));
    }

    @ParameterizedTest
    @ValueSource(booleans = {true, false})
    @DisplayName("Флаг isFree переносится в ответы API (раньше всегда был false)")
    void mapsIsFree(boolean isFree) {
        Event event = Event.builder()
                .id(UUID.randomUUID())
                .title("Test")
                .description("Desc")
                .startAt(Instant.now())
                .endAt(Instant.now())
                .format(EventFormat.OFFLINE)
                .price(isFree ? BigDecimal.ZERO : BigDecimal.valueOf(2000))
                .isFree(isFree)
                .build();

        assertEquals(isFree, mapper.toResponse(event).isFree());
        assertEquals(isFree, mapper.toSummaryResponse(event).isFree());
    }
}
