# .DefaultApi

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**createUpdateConfig**](DefaultApi.md#createUpdateConfig) | **POST** /api/update-configs | Create an update config
[**deleteUpdateConfig**](DefaultApi.md#deleteUpdateConfig) | **DELETE** /api/update-configs/{entity_id} | Delete an update config
[**getSettings**](DefaultApi.md#getSettings) | **GET** /api/settings | Get settings
[**getUpdateConfig**](DefaultApi.md#getUpdateConfig) | **GET** /api/update-configs/{entity_id} | Get an update config
[**installUpdateable**](DefaultApi.md#installUpdateable) | **POST** /api/updateables/{entityId}/install | Install an update now
[**listUpdateConfigs**](DefaultApi.md#listUpdateConfigs) | **GET** /api/update-configs | List update configs
[**listUpdateables**](DefaultApi.md#listUpdateables) | **GET** /api/updateables | List update entities
[**ping**](DefaultApi.md#ping) | **GET** /api/ping | Validate connectivity to the server
[**updateSettings**](DefaultApi.md#updateSettings) | **PUT** /api/settings | Update settings
[**updateUpdateConfig**](DefaultApi.md#updateUpdateConfig) | **PUT** /api/update-configs/{entity_id} | Update an update config


# **createUpdateConfig**
> UpdateConfig createUpdateConfig(UpdateConfig)


### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiCreateUpdateConfigRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiCreateUpdateConfigRequest = {
  
  UpdateConfig: {
    entity_id: "entity_id_example",
    install_style: "manual",
    min_age: "none",
    refresh_cadence: "1m",
  },
};

const data = await apiInstance.createUpdateConfig(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **UpdateConfig** | **UpdateConfig**|  |


### Return type

**UpdateConfig**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**201** | Created |  -  |
**0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **deleteUpdateConfig**
> void deleteUpdateConfig()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiDeleteUpdateConfigRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiDeleteUpdateConfigRequest = {
    // ID of the updateable entity
  entity_id: "entity_id_example",
};

const data = await apiInstance.deleteUpdateConfig(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **entity_id** | [**string**] | ID of the updateable entity | defaults to undefined


### Return type

**void**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**204** | No Content |  -  |
**0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **getSettings**
> Settings getSettings()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.getSettings(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**Settings**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **getUpdateConfig**
> UpdateConfig getUpdateConfig()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiGetUpdateConfigRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiGetUpdateConfigRequest = {
    // ID of the updateable entity
  entity_id: "entity_id_example",
};

const data = await apiInstance.getUpdateConfig(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **entity_id** | [**string**] | ID of the updateable entity | defaults to undefined


### Return type

**UpdateConfig**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **installUpdateable**
> void installUpdateable()

Starts the update immediately, ignoring the install style, soak and the maintenance window. Returns once Home Assistant accepted the request.

### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiInstallUpdateableRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiInstallUpdateableRequest = {
    // Home Assistant update entity
  entityId: "entityId_example",
};

const data = await apiInstance.installUpdateable(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **entityId** | [**string**] | Home Assistant update entity | defaults to undefined


### Return type

**void**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Accepted |  -  |
**0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **listUpdateConfigs**
> ListUpdateConfigsResponseBody listUpdateConfigs()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.listUpdateConfigs(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**ListUpdateConfigsResponseBody**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **listUpdateables**
> ListUpdateablesResponseBody listUpdateables()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.listUpdateables(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**ListUpdateablesResponseBody**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **ping**
> PingResponseBody ping()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.ping(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**PingResponseBody**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **updateSettings**
> Settings updateSettings(Settings)


### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiUpdateSettingsRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiUpdateSettingsRequest = {
  
  Settings: {
    default_install_style: "manual",
    default_min_age: "none",
    default_refresh_cadence: "1m",
    maintenance_duration_minutes: 15,
    maintenance_start: "23:20",
  },
};

const data = await apiInstance.updateSettings(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **Settings** | **Settings**|  |


### Return type

**Settings**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **updateUpdateConfig**
> UpdateConfig updateUpdateConfig(UpdateConfigInput)


### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiUpdateUpdateConfigRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiUpdateUpdateConfigRequest = {
    // ID of the updateable entity
  entity_id: "entity_id_example",
  
  UpdateConfigInput: {
    install_style: "manual",
    min_age: "none",
    refresh_cadence: "1m",
  },
};

const data = await apiInstance.updateUpdateConfig(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **UpdateConfigInput** | **UpdateConfigInput**|  |
 **entity_id** | [**string**] | ID of the updateable entity | defaults to undefined


### Return type

**UpdateConfig**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)


