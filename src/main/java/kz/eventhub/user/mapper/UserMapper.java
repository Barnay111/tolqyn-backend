package kz.eventhub.user.mapper;

import kz.eventhub.city.mapper.CityMapper;
import kz.eventhub.user.User;
import kz.eventhub.user.dto.UserProfileResponse;
import org.mapstruct.Mapper;
import org.mapstruct.ReportingPolicy;

@Mapper(componentModel = "spring", uses = {CityMapper.class}, unmappedTargetPolicy = ReportingPolicy.IGNORE)
public interface UserMapper {

    UserProfileResponse toProfileResponse(User user);
}
