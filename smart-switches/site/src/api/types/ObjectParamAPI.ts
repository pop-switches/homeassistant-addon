import { ResponseContext, RequestContext, HttpFile, HttpInfo } from '../http/http';
import { Configuration, ConfigurationOptions } from '../configuration'
import type { Middleware } from '../middleware';

import { Area } from '../models/Area';
import { Command } from '../models/Command';
import { Config } from '../models/Config';
import { DeviceView } from '../models/DeviceView';
import { ErrorDetail } from '../models/ErrorDetail';
import { ErrorModel } from '../models/ErrorModel';
import { Executable } from '../models/Executable';
import { FirmwareReleaseView } from '../models/FirmwareReleaseView';
import { FirmwareReleasesResponseBody } from '../models/FirmwareReleasesResponseBody';
import { GetSwitchMetadataResponseBody } from '../models/GetSwitchMetadataResponseBody';
import { LayoutDefinition } from '../models/LayoutDefinition';
import { ListAreasResponseBody } from '../models/ListAreasResponseBody';
import { ListDevicesResponseBody } from '../models/ListDevicesResponseBody';
import { ListExecutablesResponseBody } from '../models/ListExecutablesResponseBody';
import { PingResponseBody } from '../models/PingResponseBody';
import { PostHeartbeatRequestBody } from '../models/PostHeartbeatRequestBody';
import { PostMetadataRequestBody } from '../models/PostMetadataRequestBody';
import { PostPressRequestBody } from '../models/PostPressRequestBody';
import { StartUpdateRequestBody } from '../models/StartUpdateRequestBody';
import { SwitchV2 } from '../models/SwitchV2';
import { UpdateJobView } from '../models/UpdateJobView';

import { ObservableDefaultApi } from "./ObservableAPI";
import { DefaultApiRequestFactory, DefaultApiResponseProcessor} from "../apis/DefaultApi";

export interface DefaultApiCheckFirmwareRequest {
}

export interface DefaultApiGetConfigRequest {
}

export interface DefaultApiGetDeviceRequest {
    /**
     * Device id, case-insensitive
     * Defaults to: undefined
     * @type string
     * @memberof DefaultApigetDevice
     */
    id: string
}

export interface DefaultApiGetDeviceUpdateRequest {
    /**
     * Device id, case-insensitive
     * Defaults to: undefined
     * @type string
     * @memberof DefaultApigetDeviceUpdate
     */
    id: string
}

export interface DefaultApiGetFirmwareReleasesRequest {
}

export interface DefaultApiGetLayoutDefinitionsRequest {
}

export interface DefaultApiGetSwitchMetadataRequest {
    /**
     * Unique id of the device, case-insensitive
     * Defaults to: undefined
     * @type string
     * @memberof DefaultApigetSwitchMetadata
     */
    uuid: string
}

export interface DefaultApiGetSwitchV2Request {
    /**
     * Unique id of the device, case-insensitive
     * Defaults to: undefined
     * @type string
     * @memberof DefaultApigetSwitchV2
     */
    uuid: string
}

export interface DefaultApiListAreasRequest {
}

export interface DefaultApiListDevicesRequest {
}

export interface DefaultApiListExecutablesRequest {
}

export interface DefaultApiMetadataRequest {
    /**
     * 
     * @type PostMetadataRequestBody
     * @memberof DefaultApimetadata
     */
    PostMetadataRequestBody: PostMetadataRequestBody
}

export interface DefaultApiPingRequest {
}

export interface DefaultApiPostDeviceHeartbeatRequest {
    /**
     * 
     * @type PostHeartbeatRequestBody
     * @memberof DefaultApipostDeviceHeartbeat
     */
    PostHeartbeatRequestBody: PostHeartbeatRequestBody
}

export interface DefaultApiPressRequest {
    /**
     * 
     * @type PostPressRequestBody
     * @memberof DefaultApipress
     */
    PostPressRequestBody: PostPressRequestBody
}

export interface DefaultApiPutConfigRequest {
    /**
     * 
     * @type Config
     * @memberof DefaultApiputConfig
     */
    Config: Config
}

export interface DefaultApiStartDeviceUpdateRequest {
    /**
     * Device id, case-insensitive
     * Defaults to: undefined
     * @type string
     * @memberof DefaultApistartDeviceUpdate
     */
    id: string
    /**
     * 
     * @type StartUpdateRequestBody
     * @memberof DefaultApistartDeviceUpdate
     */
    StartUpdateRequestBody: StartUpdateRequestBody
}

export class ObjectDefaultApi {
    private api: ObservableDefaultApi

    public constructor(configuration: Configuration, requestFactory?: DefaultApiRequestFactory, responseProcessor?: DefaultApiResponseProcessor) {
        this.api = new ObservableDefaultApi(configuration, requestFactory, responseProcessor);
    }

    /**
     * Never installs anything. Failures are reported per repo in lastError.
     * Check GitHub for new firmware releases now
     * @param param the request object
     */
    public checkFirmwareWithHttpInfo(param: DefaultApiCheckFirmwareRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<FirmwareReleasesResponseBody>> {
        return this.api.checkFirmwareWithHttpInfo( options).toPromise();
    }

    /**
     * Never installs anything. Failures are reported per repo in lastError.
     * Check GitHub for new firmware releases now
     * @param param the request object
     */
    public checkFirmware(param: DefaultApiCheckFirmwareRequest = {}, options?: ConfigurationOptions): Promise<FirmwareReleasesResponseBody> {
        return this.api.checkFirmware( options).toPromise();
    }

    /**
     * @param param the request object
     */
    public getConfigWithHttpInfo(param: DefaultApiGetConfigRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<Config>> {
        return this.api.getConfigWithHttpInfo( options).toPromise();
    }

    /**
     * @param param the request object
     */
    public getConfig(param: DefaultApiGetConfigRequest = {}, options?: ConfigurationOptions): Promise<Config> {
        return this.api.getConfig( options).toPromise();
    }

    /**
     * Get a device
     * @param param the request object
     */
    public getDeviceWithHttpInfo(param: DefaultApiGetDeviceRequest, options?: ConfigurationOptions): Promise<HttpInfo<DeviceView>> {
        return this.api.getDeviceWithHttpInfo(param.id,  options).toPromise();
    }

    /**
     * Get a device
     * @param param the request object
     */
    public getDevice(param: DefaultApiGetDeviceRequest, options?: ConfigurationOptions): Promise<DeviceView> {
        return this.api.getDevice(param.id,  options).toPromise();
    }

    /**
     * Updates are kept in memory: after an add-on restart no update is known.
     * Get the progress of a device\'s latest update
     * @param param the request object
     */
    public getDeviceUpdateWithHttpInfo(param: DefaultApiGetDeviceUpdateRequest, options?: ConfigurationOptions): Promise<HttpInfo<UpdateJobView>> {
        return this.api.getDeviceUpdateWithHttpInfo(param.id,  options).toPromise();
    }

    /**
     * Updates are kept in memory: after an add-on restart no update is known.
     * Get the progress of a device\'s latest update
     * @param param the request object
     */
    public getDeviceUpdate(param: DefaultApiGetDeviceUpdateRequest, options?: ConfigurationOptions): Promise<UpdateJobView> {
        return this.api.getDeviceUpdate(param.id,  options).toPromise();
    }

    /**
     * Get the latest known release of each firmware repo
     * @param param the request object
     */
    public getFirmwareReleasesWithHttpInfo(param: DefaultApiGetFirmwareReleasesRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<FirmwareReleasesResponseBody>> {
        return this.api.getFirmwareReleasesWithHttpInfo( options).toPromise();
    }

    /**
     * Get the latest known release of each firmware repo
     * @param param the request object
     */
    public getFirmwareReleases(param: DefaultApiGetFirmwareReleasesRequest = {}, options?: ConfigurationOptions): Promise<FirmwareReleasesResponseBody> {
        return this.api.getFirmwareReleases( options).toPromise();
    }

    /**
     * Returns the definitions of all supported layout versions, including which buttons they support
     * Get available layout definitions
     * @param param the request object
     */
    public getLayoutDefinitionsWithHttpInfo(param: DefaultApiGetLayoutDefinitionsRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<{ [key: string]: LayoutDefinition; }>> {
        return this.api.getLayoutDefinitionsWithHttpInfo( options).toPromise();
    }

    /**
     * Returns the definitions of all supported layout versions, including which buttons they support
     * Get available layout definitions
     * @param param the request object
     */
    public getLayoutDefinitions(param: DefaultApiGetLayoutDefinitionsRequest = {}, options?: ConfigurationOptions): Promise<{ [key: string]: LayoutDefinition; }> {
        return this.api.getLayoutDefinitions( options).toPromise();
    }

    /**
     * Get the latest metadata reported by a switch
     * @param param the request object
     */
    public getSwitchMetadataWithHttpInfo(param: DefaultApiGetSwitchMetadataRequest, options?: ConfigurationOptions): Promise<HttpInfo<GetSwitchMetadataResponseBody>> {
        return this.api.getSwitchMetadataWithHttpInfo(param.uuid,  options).toPromise();
    }

    /**
     * Get the latest metadata reported by a switch
     * @param param the request object
     */
    public getSwitchMetadata(param: DefaultApiGetSwitchMetadataRequest, options?: ConfigurationOptions): Promise<GetSwitchMetadataResponseBody> {
        return this.api.getSwitchMetadata(param.uuid,  options).toPromise();
    }

    /**
     * @param param the request object
     */
    public getSwitchV2WithHttpInfo(param: DefaultApiGetSwitchV2Request, options?: ConfigurationOptions): Promise<HttpInfo<SwitchV2>> {
        return this.api.getSwitchV2WithHttpInfo(param.uuid,  options).toPromise();
    }

    /**
     * @param param the request object
     */
    public getSwitchV2(param: DefaultApiGetSwitchV2Request, options?: ConfigurationOptions): Promise<SwitchV2> {
        return this.api.getSwitchV2(param.uuid,  options).toPromise();
    }

    /**
     * List the areas configured in Home Assistant
     * @param param the request object
     */
    public listAreasWithHttpInfo(param: DefaultApiListAreasRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<ListAreasResponseBody>> {
        return this.api.listAreasWithHttpInfo( options).toPromise();
    }

    /**
     * List the areas configured in Home Assistant
     * @param param the request object
     */
    public listAreas(param: DefaultApiListAreasRequest = {}, options?: ConfigurationOptions): Promise<ListAreasResponseBody> {
        return this.api.listAreas( options).toPromise();
    }

    /**
     * List devices that have sent a heartbeat
     * @param param the request object
     */
    public listDevicesWithHttpInfo(param: DefaultApiListDevicesRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<ListDevicesResponseBody>> {
        return this.api.listDevicesWithHttpInfo( options).toPromise();
    }

    /**
     * List devices that have sent a heartbeat
     * @param param the request object
     */
    public listDevices(param: DefaultApiListDevicesRequest = {}, options?: ConfigurationOptions): Promise<ListDevicesResponseBody> {
        return this.api.listDevices( options).toPromise();
    }

    /**
     * @param param the request object
     */
    public listExecutablesWithHttpInfo(param: DefaultApiListExecutablesRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<ListExecutablesResponseBody>> {
        return this.api.listExecutablesWithHttpInfo( options).toPromise();
    }

    /**
     * @param param the request object
     */
    public listExecutables(param: DefaultApiListExecutablesRequest = {}, options?: ConfigurationOptions): Promise<ListExecutablesResponseBody> {
        return this.api.listExecutables( options).toPromise();
    }

    /**
     * Records the latest metadata reported by a switch. The server stamps the time of the report. Metadata is stored per device uuid. The switch does not need to exist in the config.
     * Report switch metadata
     * @param param the request object
     */
    public metadataWithHttpInfo(param: DefaultApiMetadataRequest, options?: ConfigurationOptions): Promise<HttpInfo<void>> {
        return this.api.metadataWithHttpInfo(param.PostMetadataRequestBody,  options).toPromise();
    }

    /**
     * Records the latest metadata reported by a switch. The server stamps the time of the report. Metadata is stored per device uuid. The switch does not need to exist in the config.
     * Report switch metadata
     * @param param the request object
     */
    public metadata(param: DefaultApiMetadataRequest, options?: ConfigurationOptions): Promise<void> {
        return this.api.metadata(param.PostMetadataRequestBody,  options).toPromise();
    }

    /**
     * Validate connectivity to the server
     * @param param the request object
     */
    public pingWithHttpInfo(param: DefaultApiPingRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<PingResponseBody>> {
        return this.api.pingWithHttpInfo( options).toPromise();
    }

    /**
     * Validate connectivity to the server
     * @param param the request object
     */
    public ping(param: DefaultApiPingRequest = {}, options?: ConfigurationOptions): Promise<PingResponseBody> {
        return this.api.ping( options).toPromise();
    }

    /**
     * Sent by switch firmware on boot, every ~5 minutes and after an update. Records the device by its id; the device need not be configured as a switch. A 200 also confirms a freshly installed update on the device.
     * Report a device heartbeat
     * @param param the request object
     */
    public postDeviceHeartbeatWithHttpInfo(param: DefaultApiPostDeviceHeartbeatRequest, options?: ConfigurationOptions): Promise<HttpInfo<void>> {
        return this.api.postDeviceHeartbeatWithHttpInfo(param.PostHeartbeatRequestBody,  options).toPromise();
    }

    /**
     * Sent by switch firmware on boot, every ~5 minutes and after an update. Records the device by its id; the device need not be configured as a switch. A 200 also confirms a freshly installed update on the device.
     * Report a device heartbeat
     * @param param the request object
     */
    public postDeviceHeartbeat(param: DefaultApiPostDeviceHeartbeatRequest, options?: ConfigurationOptions): Promise<void> {
        return this.api.postDeviceHeartbeat(param.PostHeartbeatRequestBody,  options).toPromise();
    }

    /**
     * @param param the request object
     */
    public pressWithHttpInfo(param: DefaultApiPressRequest, options?: ConfigurationOptions): Promise<HttpInfo<any>> {
        return this.api.pressWithHttpInfo(param.PostPressRequestBody,  options).toPromise();
    }

    /**
     * @param param the request object
     */
    public press(param: DefaultApiPressRequest, options?: ConfigurationOptions): Promise<any> {
        return this.api.press(param.PostPressRequestBody,  options).toPromise();
    }

    /**
     * @param param the request object
     */
    public putConfigWithHttpInfo(param: DefaultApiPutConfigRequest, options?: ConfigurationOptions): Promise<HttpInfo<Config>> {
        return this.api.putConfigWithHttpInfo(param.Config,  options).toPromise();
    }

    /**
     * @param param the request object
     */
    public putConfig(param: DefaultApiPutConfigRequest, options?: ConfigurationOptions): Promise<Config> {
        return this.api.putConfig(param.Config,  options).toPromise();
    }

    /**
     * Pushes the latest firmware release to the device over the LAN. One update runs at a time. Poll GET on the same path for progress.
     * Update a device\'s firmware
     * @param param the request object
     */
    public startDeviceUpdateWithHttpInfo(param: DefaultApiStartDeviceUpdateRequest, options?: ConfigurationOptions): Promise<HttpInfo<UpdateJobView>> {
        return this.api.startDeviceUpdateWithHttpInfo(param.id, param.StartUpdateRequestBody,  options).toPromise();
    }

    /**
     * Pushes the latest firmware release to the device over the LAN. One update runs at a time. Poll GET on the same path for progress.
     * Update a device\'s firmware
     * @param param the request object
     */
    public startDeviceUpdate(param: DefaultApiStartDeviceUpdateRequest, options?: ConfigurationOptions): Promise<UpdateJobView> {
        return this.api.startDeviceUpdate(param.id, param.StartUpdateRequestBody,  options).toPromise();
    }

}
