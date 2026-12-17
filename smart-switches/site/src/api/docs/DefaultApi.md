# .DefaultApi

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**checkFirmware**](DefaultApi.md#checkFirmware) | **POST** /api/firmware/check | Check GitHub for new firmware releases now
[**getConfig**](DefaultApi.md#getConfig) | **GET** /api/config | 
[**getDevice**](DefaultApi.md#getDevice) | **GET** /api/devices/{id} | Get a device
[**getDeviceUpdate**](DefaultApi.md#getDeviceUpdate) | **GET** /api/devices/{id}/update | Get the progress of a device\&#39;s latest update
[**getFirmwareReleases**](DefaultApi.md#getFirmwareReleases) | **GET** /api/firmware/releases | Get the latest known release of each firmware repo
[**getLayoutDefinitions**](DefaultApi.md#getLayoutDefinitions) | **GET** /api/layout-definitions | Get available layout definitions
[**getSwitchMetadata**](DefaultApi.md#getSwitchMetadata) | **GET** /api/switches-v2/{uuid}/metadata | Get the latest metadata reported by a switch
[**getSwitchV2**](DefaultApi.md#getSwitchV2) | **GET** /api/switches-v2/{uuid} | 
[**listAreas**](DefaultApi.md#listAreas) | **GET** /api/areas | List the areas configured in Home Assistant
[**listDevices**](DefaultApi.md#listDevices) | **GET** /api/devices | List devices that have sent a heartbeat
[**listExecutables**](DefaultApi.md#listExecutables) | **GET** /api/executables | 
[**metadata**](DefaultApi.md#metadata) | **POST** /api/metadata | Report switch metadata
[**ping**](DefaultApi.md#ping) | **GET** /api/ping | Validate connectivity to the server
[**postDeviceHeartbeat**](DefaultApi.md#postDeviceHeartbeat) | **POST** /api/devices/heartbeat | Report a device heartbeat
[**press**](DefaultApi.md#press) | **POST** /api/press | 
[**putConfig**](DefaultApi.md#putConfig) | **PUT** /api/config | 
[**startDeviceUpdate**](DefaultApi.md#startDeviceUpdate) | **POST** /api/devices/{id}/update | Update a device\&#39;s firmware


# **checkFirmware**
> FirmwareReleasesResponseBody checkFirmware()

Never installs anything. Failures are reported per repo in lastError.

### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.checkFirmware(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**FirmwareReleasesResponseBody**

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

# **getConfig**
> Config getConfig()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.getConfig(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**Config**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **getDevice**
> DeviceView getDevice()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiGetDeviceRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiGetDeviceRequest = {
    // Device id, case-insensitive
  id: "E6614103E7A5A437",
};

const data = await apiInstance.getDevice(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | [**string**] | Device id, case-insensitive | defaults to undefined


### Return type

**DeviceView**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **getDeviceUpdate**
> UpdateJobView getDeviceUpdate()

Updates are kept in memory: after an add-on restart no update is known.

### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiGetDeviceUpdateRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiGetDeviceUpdateRequest = {
    // Device id, case-insensitive
  id: "E6614103E7A5A437",
};

const data = await apiInstance.getDeviceUpdate(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | [**string**] | Device id, case-insensitive | defaults to undefined


### Return type

**UpdateJobView**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **getFirmwareReleases**
> FirmwareReleasesResponseBody getFirmwareReleases()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.getFirmwareReleases(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**FirmwareReleasesResponseBody**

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

# **getLayoutDefinitions**
> { [key: string]: LayoutDefinition; } getLayoutDefinitions()

Returns the definitions of all supported layout versions, including which buttons they support

### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.getLayoutDefinitions(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**{ [key: string]: LayoutDefinition; }**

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

# **getSwitchMetadata**
> GetSwitchMetadataResponseBody getSwitchMetadata()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiGetSwitchMetadataRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiGetSwitchMetadataRequest = {
    // Unique id of the device, case-insensitive
  uuid: "E6614103E7A5A437",
};

const data = await apiInstance.getSwitchMetadata(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **uuid** | [**string**] | Unique id of the device, case-insensitive | defaults to undefined


### Return type

**GetSwitchMetadataResponseBody**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **getSwitchV2**
> SwitchV2 getSwitchV2()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiGetSwitchV2Request } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiGetSwitchV2Request = {
    // Unique id of the device, case-insensitive
  uuid: "E6614103E7A5A437",
};

const data = await apiInstance.getSwitchV2(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **uuid** | [**string**] | Unique id of the device, case-insensitive | defaults to undefined


### Return type

**SwitchV2**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **listAreas**
> ListAreasResponseBody listAreas()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.listAreas(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**ListAreasResponseBody**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **listDevices**
> ListDevicesResponseBody listDevices()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.listDevices(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**ListDevicesResponseBody**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **listExecutables**
> ListExecutablesResponseBody listExecutables()


### Example


```typescript
import { createConfiguration, DefaultApi } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request = {};

const data = await apiInstance.listExecutables(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters
This endpoint does not need any parameter.


### Return type

**ListExecutablesResponseBody**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **metadata**
> void metadata(PostMetadataRequestBody)

Records the latest metadata reported by a switch. The server stamps the time of the report. Metadata is stored per device uuid. The switch does not need to exist in the config.

### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiMetadataRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiMetadataRequest = {
  
  PostMetadataRequestBody: {
    layout: "layout_example",
    _switch: "_switch_example",
    uuid: "uuid_example",
    version: "version_example",
  },
};

const data = await apiInstance.metadata(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **PostMetadataRequestBody** | **PostMetadataRequestBody**|  |


### Return type

**void**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |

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

# **postDeviceHeartbeat**
> void postDeviceHeartbeat(PostHeartbeatRequestBody)

Sent by switch firmware on boot, every ~5 minutes and after an update. Records the device by its id; the device need not be configured as a switch. A 200 also confirms a freshly installed update on the device.

### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiPostDeviceHeartbeatRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiPostDeviceHeartbeatRequest = {
  
  PostHeartbeatRequestBody: {
    device_id: "device_id_example",
    free_mem: 1,
    ip: "ip_example",
    last_boot_reason: "last_boot_reason_example",
    layout: "layout_example",
    mac: "mac_example",
    micropython_version: "micropython_version_example",
    name: "name_example",
    ota_capable: true,
    rssi: 1,
    uptime_s: 0,
    version: "version_example",
  },
};

const data = await apiInstance.postDeviceHeartbeat(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **PostHeartbeatRequestBody** | **PostHeartbeatRequestBody**|  |


### Return type

**void**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**400** | Bad Request |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **press**
> any press(PostPressRequestBody)


### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiPressRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiPressRequest = {
  
  PostPressRequestBody: {
    key: "key_example",
    layout: "layout_example",
    _switch: "_switch_example",
    uuid: "uuid_example",
  },
};

const data = await apiInstance.press(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **PostPressRequestBody** | **PostPressRequestBody**|  |


### Return type

**any**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**400** | Bad Request |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **putConfig**
> Config putConfig(Config)


### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiPutConfigRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiPutConfigRequest = {
  
  Config: {
    switchesV2: {
      "key": {
        areaId: "areaId_example",
        buttons: {
          "key": {
            cmd: "cmd_example",
            color: [
              1,
            ],
          },
        },
        flipped: true,
        layoutVersion: "layoutVersion_example",
        name: "name_example",
        uuid: "uuid_example",
      },
    },
  },
};

const data = await apiInstance.putConfig(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **Config** | **Config**|  |


### Return type

**Config**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**200** | OK |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)

# **startDeviceUpdate**
> UpdateJobView startDeviceUpdate(StartUpdateRequestBody)

Pushes the latest firmware release to the device over the LAN. One update runs at a time. Poll GET on the same path for progress.

### Example


```typescript
import { createConfiguration, DefaultApi } from '';
import type { DefaultApiStartDeviceUpdateRequest } from '';

const configuration = createConfiguration();
const apiInstance = new DefaultApi(configuration);

const request: DefaultApiStartDeviceUpdateRequest = {
    // Device id, case-insensitive
  id: "E6614103E7A5A437",
  
  StartUpdateRequestBody: {
    version: "version_example",
  },
};

const data = await apiInstance.startDeviceUpdate(request);
console.log('API called successfully. Returned data:', data);
```


### Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **StartUpdateRequestBody** | **StartUpdateRequestBody**|  |
 **id** | [**string**] | Device id, case-insensitive | defaults to undefined


### Return type

**UpdateJobView**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json, application/problem+json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
**202** | Accepted |  -  |
**404** | Not Found |  -  |
**409** | Conflict |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](README.md#documentation-for-api-endpoints) [[Back to Model list]](README.md#documentation-for-models) [[Back to README]](README.md)


