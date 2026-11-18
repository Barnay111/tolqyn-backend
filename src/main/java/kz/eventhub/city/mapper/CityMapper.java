package kz.eventhub.city.mapper;

import kz.eventhub.city.City;
import kz.eventhub.city.dto.CityResponse;
import org.mapstruct.Mapper;
import org.mapstruct.ReportingPolicy;

import java.util.List;

@Mapper(componentModel = "spring", unmappedTargetPolicy = ReportingPolicy.IGNORE)
public interface CityMapper {

    CityResponse toResponse(City city);

    List<CityResponse> toResponseList(List<City> cities);
}
