package kz.eventhub.city;

import kz.eventhub.city.dto.CityResponse;
import kz.eventhub.city.mapper.CityMapper;
import org.springframework.cache.annotation.Cacheable;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;

@Service
public class CityService {

    private final CityRepository cityRepository;
    private final CityMapper cityMapper;

    public CityService(CityRepository cityRepository, CityMapper cityMapper) {
        this.cityRepository = cityRepository;
        this.cityMapper = cityMapper;
    }

    @Transactional(readOnly = true)
    @Cacheable(value = "cities")
    public List<CityResponse> getAllCities() {
        return cityMapper.toResponseList(cityRepository.findAll());
    }
}
