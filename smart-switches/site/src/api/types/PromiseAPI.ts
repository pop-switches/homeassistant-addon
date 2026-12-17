import { ResponseContext, RequestContext, HttpFile, HttpInfo } from '../http/http';
import { Configuration, PromiseConfigurationOptions, wrapOptions } from '../configuration'
import { PromiseMiddleware, Middleware, PromiseMiddlewareWrapper } from '../middleware';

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
import { ObservableDefaultApi } from './ObservableAPI';

import { DefaultApiRequestFactory, DefaultApiResponseProcessor} from "../apis/DefaultApi";
export class PromiseDefaultApi {
    private api: ObservableDefaultApi

    public constructor(
        configuration: Configuration,
        requestFactory?: DefaultApiRequestFactory,
        responseProcessor?: DefaultApiResponseProcessor
    ) {
        this.api = new ObservableDefaultApi(configuration, requestFactory, responseProcessor);
    }

    /**
     * Never installs anything. Failures are reported per repo in lastError.
     * Check GitHub for new firmware releases now
     */
    public checkFirmwareWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<FirmwareReleasesResponseBody>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.checkFirmwareWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     * Never installs anything. Failures are reported per repo in lastError.
     * Check GitHub for new firmware releases now
     */
    public checkFirmware(_options?: PromiseConfigurationOptions): Promise<FirmwareReleasesResponseBody> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.checkFirmware(observableOptions);
        return result.toPromise();
    }

    /**
     */
    public getConfigWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<Config>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getConfigWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     */
    public getConfig(_options?: PromiseConfigurationOptions): Promise<Config> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getConfig(observableOptions);
        return result.toPromise();
    }

    /**
     * Get a device
     * @param id Device id, case-insensitive
     */
    public getDeviceWithHttpInfo(id: string, _options?: PromiseConfigurationOptions): Promise<HttpInfo<DeviceView>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getDeviceWithHttpInfo(id, observableOptions);
        return result.toPromise();
    }

    /**
     * Get a device
     * @param id Device id, case-insensitive
     */
    public getDevice(id: string, _options?: PromiseConfigurationOptions): Promise<DeviceView> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getDevice(id, observableOptions);
        return result.toPromise();
    }

    /**
     * Updates are kept in memory: after an add-on restart no update is known.
     * Get the progress of a device\'s latest update
     * @param id Device id, case-insensitive
     */
    public getDeviceUpdateWithHttpInfo(id: string, _options?: PromiseConfigurationOptions): Promise<HttpInfo<UpdateJobView>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getDeviceUpdateWithHttpInfo(id, observableOptions);
        return result.toPromise();
    }

    /**
     * Updates are kept in memory: after an add-on restart no update is known.
     * Get the progress of a device\'s latest update
     * @param id Device id, case-insensitive
     */
    public getDeviceUpdate(id: string, _options?: PromiseConfigurationOptions): Promise<UpdateJobView> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getDeviceUpdate(id, observableOptions);
        return result.toPromise();
    }

    /**
     * Get the latest known release of each firmware repo
     */
    public getFirmwareReleasesWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<FirmwareReleasesResponseBody>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getFirmwareReleasesWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     * Get the latest known release of each firmware repo
     */
    public getFirmwareReleases(_options?: PromiseConfigurationOptions): Promise<FirmwareReleasesResponseBody> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getFirmwareReleases(observableOptions);
        return result.toPromise();
    }

    /**
     * Returns the definitions of all supported layout versions, including which buttons they support
     * Get available layout definitions
     */
    public getLayoutDefinitionsWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<{ [key: string]: LayoutDefinition; }>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getLayoutDefinitionsWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     * Returns the definitions of all supported layout versions, including which buttons they support
     * Get available layout definitions
     */
    public getLayoutDefinitions(_options?: PromiseConfigurationOptions): Promise<{ [key: string]: LayoutDefinition; }> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getLayoutDefinitions(observableOptions);
        return result.toPromise();
    }

    /**
     * Get the latest metadata reported by a switch
     * @param uuid Unique id of the device, case-insensitive
     */
    public getSwitchMetadataWithHttpInfo(uuid: string, _options?: PromiseConfigurationOptions): Promise<HttpInfo<GetSwitchMetadataResponseBody>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getSwitchMetadataWithHttpInfo(uuid, observableOptions);
        return result.toPromise();
    }

    /**
     * Get the latest metadata reported by a switch
     * @param uuid Unique id of the device, case-insensitive
     */
    public getSwitchMetadata(uuid: string, _options?: PromiseConfigurationOptions): Promise<GetSwitchMetadataResponseBody> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getSwitchMetadata(uuid, observableOptions);
        return result.toPromise();
    }

    /**
     * @param uuid Unique id of the device, case-insensitive
     */
    public getSwitchV2WithHttpInfo(uuid: string, _options?: PromiseConfigurationOptions): Promise<HttpInfo<SwitchV2>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getSwitchV2WithHttpInfo(uuid, observableOptions);
        return result.toPromise();
    }

    /**
     * @param uuid Unique id of the device, case-insensitive
     */
    public getSwitchV2(uuid: string, _options?: PromiseConfigurationOptions): Promise<SwitchV2> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getSwitchV2(uuid, observableOptions);
        return result.toPromise();
    }

    /**
     * List the areas configured in Home Assistant
     */
    public listAreasWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<ListAreasResponseBody>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.listAreasWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     * List the areas configured in Home Assistant
     */
    public listAreas(_options?: PromiseConfigurationOptions): Promise<ListAreasResponseBody> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.listAreas(observableOptions);
        return result.toPromise();
    }

    /**
     * List devices that have sent a heartbeat
     */
    public listDevicesWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<ListDevicesResponseBody>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.listDevicesWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     * List devices that have sent a heartbeat
     */
    public listDevices(_options?: PromiseConfigurationOptions): Promise<ListDevicesResponseBody> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.listDevices(observableOptions);
        return result.toPromise();
    }

    /**
     */
    public listExecutablesWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<ListExecutablesResponseBody>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.listExecutablesWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     */
    public listExecutables(_options?: PromiseConfigurationOptions): Promise<ListExecutablesResponseBody> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.listExecutables(observableOptions);
        return result.toPromise();
    }

    /**
     * Records the latest metadata reported by a switch. The server stamps the time of the report. Metadata is stored per device uuid. The switch does not need to exist in the config.
     * Report switch metadata
     * @param PostMetadataRequestBody
     */
    public metadataWithHttpInfo(PostMetadataRequestBody: PostMetadataRequestBody, _options?: PromiseConfigurationOptions): Promise<HttpInfo<void>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.metadataWithHttpInfo(PostMetadataRequestBody, observableOptions);
        return result.toPromise();
    }

    /**
     * Records the latest metadata reported by a switch. The server stamps the time of the report. Metadata is stored per device uuid. The switch does not need to exist in the config.
     * Report switch metadata
     * @param PostMetadataRequestBody
     */
    public metadata(PostMetadataRequestBody: PostMetadataRequestBody, _options?: PromiseConfigurationOptions): Promise<void> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.metadata(PostMetadataRequestBody, observableOptions);
        return result.toPromise();
    }

    /**
     * Validate connectivity to the server
     */
    public pingWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<PingResponseBody>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.pingWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     * Validate connectivity to the server
     */
    public ping(_options?: PromiseConfigurationOptions): Promise<PingResponseBody> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.ping(observableOptions);
        return result.toPromise();
    }

    /**
     * Sent by switch firmware on boot, every ~5 minutes and after an update. Records the device by its id; the device need not be configured as a switch. A 200 also confirms a freshly installed update on the device.
     * Report a device heartbeat
     * @param PostHeartbeatRequestBody
     */
    public postDeviceHeartbeatWithHttpInfo(PostHeartbeatRequestBody: PostHeartbeatRequestBody, _options?: PromiseConfigurationOptions): Promise<HttpInfo<void>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.postDeviceHeartbeatWithHttpInfo(PostHeartbeatRequestBody, observableOptions);
        return result.toPromise();
    }

    /**
     * Sent by switch firmware on boot, every ~5 minutes and after an update. Records the device by its id; the device need not be configured as a switch. A 200 also confirms a freshly installed update on the device.
     * Report a device heartbeat
     * @param PostHeartbeatRequestBody
     */
    public postDeviceHeartbeat(PostHeartbeatRequestBody: PostHeartbeatRequestBody, _options?: PromiseConfigurationOptions): Promise<void> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.postDeviceHeartbeat(PostHeartbeatRequestBody, observableOptions);
        return result.toPromise();
    }

    /**
     * @param PostPressRequestBody
     */
    public pressWithHttpInfo(PostPressRequestBody: PostPressRequestBody, _options?: PromiseConfigurationOptions): Promise<HttpInfo<any>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.pressWithHttpInfo(PostPressRequestBody, observableOptions);
        return result.toPromise();
    }

    /**
     * @param PostPressRequestBody
     */
    public press(PostPressRequestBody: PostPressRequestBody, _options?: PromiseConfigurationOptions): Promise<any> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.press(PostPressRequestBody, observableOptions);
        return result.toPromise();
    }

    /**
     * @param Config
     */
    public putConfigWithHttpInfo(Config: Config, _options?: PromiseConfigurationOptions): Promise<HttpInfo<Config>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.putConfigWithHttpInfo(Config, observableOptions);
        return result.toPromise();
    }

    /**
     * @param Config
     */
    public putConfig(Config: Config, _options?: PromiseConfigurationOptions): Promise<Config> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.putConfig(Config, observableOptions);
        return result.toPromise();
    }

    /**
     * Pushes the latest firmware release to the device over the LAN. One update runs at a time. Poll GET on the same path for progress.
     * Update a device\'s firmware
     * @param id Device id, case-insensitive
     * @param StartUpdateRequestBody
     */
    public startDeviceUpdateWithHttpInfo(id: string, StartUpdateRequestBody: StartUpdateRequestBody, _options?: PromiseConfigurationOptions): Promise<HttpInfo<UpdateJobView>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.startDeviceUpdateWithHttpInfo(id, StartUpdateRequestBody, observableOptions);
        return result.toPromise();
    }

    /**
     * Pushes the latest firmware release to the device over the LAN. One update runs at a time. Poll GET on the same path for progress.
     * Update a device\'s firmware
     * @param id Device id, case-insensitive
     * @param StartUpdateRequestBody
     */
    public startDeviceUpdate(id: string, StartUpdateRequestBody: StartUpdateRequestBody, _options?: PromiseConfigurationOptions): Promise<UpdateJobView> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.startDeviceUpdate(id, StartUpdateRequestBody, observableOptions);
        return result.toPromise();
    }


}



