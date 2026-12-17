import { ResponseContext, RequestContext, HttpFile, HttpInfo } from '../http/http';
import { Configuration, ConfigurationOptions, mergeConfiguration } from '../configuration'
import type { Middleware } from '../middleware';
import { Observable, of, from } from '../rxjsStub';
import {mergeMap, map} from  '../rxjsStub';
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

import { DefaultApiRequestFactory, DefaultApiResponseProcessor} from "../apis/DefaultApi";
export class ObservableDefaultApi {
    private requestFactory: DefaultApiRequestFactory;
    private responseProcessor: DefaultApiResponseProcessor;
    private configuration: Configuration;

    public constructor(
        configuration: Configuration,
        requestFactory?: DefaultApiRequestFactory,
        responseProcessor?: DefaultApiResponseProcessor
    ) {
        this.configuration = configuration;
        this.requestFactory = requestFactory || new DefaultApiRequestFactory(configuration);
        this.responseProcessor = responseProcessor || new DefaultApiResponseProcessor();
    }

    /**
     * Never installs anything. Failures are reported per repo in lastError.
     * Check GitHub for new firmware releases now
     */
    public checkFirmwareWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<FirmwareReleasesResponseBody>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.checkFirmware(_config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.checkFirmwareWithHttpInfo(rsp)));
            }));
    }

    /**
     * Never installs anything. Failures are reported per repo in lastError.
     * Check GitHub for new firmware releases now
     */
    public checkFirmware(_options?: ConfigurationOptions): Observable<FirmwareReleasesResponseBody> {
        return this.checkFirmwareWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<FirmwareReleasesResponseBody>) => apiResponse.data));
    }

    /**
     */
    public getConfigWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<Config>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.getConfig(_config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.getConfigWithHttpInfo(rsp)));
            }));
    }

    /**
     */
    public getConfig(_options?: ConfigurationOptions): Observable<Config> {
        return this.getConfigWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<Config>) => apiResponse.data));
    }

    /**
     * Get a device
     * @param id Device id, case-insensitive
     */
    public getDeviceWithHttpInfo(id: string, _options?: ConfigurationOptions): Observable<HttpInfo<DeviceView>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.getDevice(id, _config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.getDeviceWithHttpInfo(rsp)));
            }));
    }

    /**
     * Get a device
     * @param id Device id, case-insensitive
     */
    public getDevice(id: string, _options?: ConfigurationOptions): Observable<DeviceView> {
        return this.getDeviceWithHttpInfo(id, _options).pipe(map((apiResponse: HttpInfo<DeviceView>) => apiResponse.data));
    }

    /**
     * Updates are kept in memory: after an add-on restart no update is known.
     * Get the progress of a device\'s latest update
     * @param id Device id, case-insensitive
     */
    public getDeviceUpdateWithHttpInfo(id: string, _options?: ConfigurationOptions): Observable<HttpInfo<UpdateJobView>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.getDeviceUpdate(id, _config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.getDeviceUpdateWithHttpInfo(rsp)));
            }));
    }

    /**
     * Updates are kept in memory: after an add-on restart no update is known.
     * Get the progress of a device\'s latest update
     * @param id Device id, case-insensitive
     */
    public getDeviceUpdate(id: string, _options?: ConfigurationOptions): Observable<UpdateJobView> {
        return this.getDeviceUpdateWithHttpInfo(id, _options).pipe(map((apiResponse: HttpInfo<UpdateJobView>) => apiResponse.data));
    }

    /**
     * Get the latest known release of each firmware repo
     */
    public getFirmwareReleasesWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<FirmwareReleasesResponseBody>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.getFirmwareReleases(_config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.getFirmwareReleasesWithHttpInfo(rsp)));
            }));
    }

    /**
     * Get the latest known release of each firmware repo
     */
    public getFirmwareReleases(_options?: ConfigurationOptions): Observable<FirmwareReleasesResponseBody> {
        return this.getFirmwareReleasesWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<FirmwareReleasesResponseBody>) => apiResponse.data));
    }

    /**
     * Returns the definitions of all supported layout versions, including which buttons they support
     * Get available layout definitions
     */
    public getLayoutDefinitionsWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<{ [key: string]: LayoutDefinition; }>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.getLayoutDefinitions(_config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.getLayoutDefinitionsWithHttpInfo(rsp)));
            }));
    }

    /**
     * Returns the definitions of all supported layout versions, including which buttons they support
     * Get available layout definitions
     */
    public getLayoutDefinitions(_options?: ConfigurationOptions): Observable<{ [key: string]: LayoutDefinition; }> {
        return this.getLayoutDefinitionsWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<{ [key: string]: LayoutDefinition; }>) => apiResponse.data));
    }

    /**
     * Get the latest metadata reported by a switch
     * @param uuid Unique id of the device, case-insensitive
     */
    public getSwitchMetadataWithHttpInfo(uuid: string, _options?: ConfigurationOptions): Observable<HttpInfo<GetSwitchMetadataResponseBody>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.getSwitchMetadata(uuid, _config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.getSwitchMetadataWithHttpInfo(rsp)));
            }));
    }

    /**
     * Get the latest metadata reported by a switch
     * @param uuid Unique id of the device, case-insensitive
     */
    public getSwitchMetadata(uuid: string, _options?: ConfigurationOptions): Observable<GetSwitchMetadataResponseBody> {
        return this.getSwitchMetadataWithHttpInfo(uuid, _options).pipe(map((apiResponse: HttpInfo<GetSwitchMetadataResponseBody>) => apiResponse.data));
    }

    /**
     * @param uuid Unique id of the device, case-insensitive
     */
    public getSwitchV2WithHttpInfo(uuid: string, _options?: ConfigurationOptions): Observable<HttpInfo<SwitchV2>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.getSwitchV2(uuid, _config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.getSwitchV2WithHttpInfo(rsp)));
            }));
    }

    /**
     * @param uuid Unique id of the device, case-insensitive
     */
    public getSwitchV2(uuid: string, _options?: ConfigurationOptions): Observable<SwitchV2> {
        return this.getSwitchV2WithHttpInfo(uuid, _options).pipe(map((apiResponse: HttpInfo<SwitchV2>) => apiResponse.data));
    }

    /**
     * List the areas configured in Home Assistant
     */
    public listAreasWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<ListAreasResponseBody>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.listAreas(_config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.listAreasWithHttpInfo(rsp)));
            }));
    }

    /**
     * List the areas configured in Home Assistant
     */
    public listAreas(_options?: ConfigurationOptions): Observable<ListAreasResponseBody> {
        return this.listAreasWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<ListAreasResponseBody>) => apiResponse.data));
    }

    /**
     * List devices that have sent a heartbeat
     */
    public listDevicesWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<ListDevicesResponseBody>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.listDevices(_config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.listDevicesWithHttpInfo(rsp)));
            }));
    }

    /**
     * List devices that have sent a heartbeat
     */
    public listDevices(_options?: ConfigurationOptions): Observable<ListDevicesResponseBody> {
        return this.listDevicesWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<ListDevicesResponseBody>) => apiResponse.data));
    }

    /**
     */
    public listExecutablesWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<ListExecutablesResponseBody>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.listExecutables(_config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.listExecutablesWithHttpInfo(rsp)));
            }));
    }

    /**
     */
    public listExecutables(_options?: ConfigurationOptions): Observable<ListExecutablesResponseBody> {
        return this.listExecutablesWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<ListExecutablesResponseBody>) => apiResponse.data));
    }

    /**
     * Records the latest metadata reported by a switch. The server stamps the time of the report. Metadata is stored per device uuid. The switch does not need to exist in the config.
     * Report switch metadata
     * @param PostMetadataRequestBody
     */
    public metadataWithHttpInfo(PostMetadataRequestBody: PostMetadataRequestBody, _options?: ConfigurationOptions): Observable<HttpInfo<void>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.metadata(PostMetadataRequestBody, _config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.metadataWithHttpInfo(rsp)));
            }));
    }

    /**
     * Records the latest metadata reported by a switch. The server stamps the time of the report. Metadata is stored per device uuid. The switch does not need to exist in the config.
     * Report switch metadata
     * @param PostMetadataRequestBody
     */
    public metadata(PostMetadataRequestBody: PostMetadataRequestBody, _options?: ConfigurationOptions): Observable<void> {
        return this.metadataWithHttpInfo(PostMetadataRequestBody, _options).pipe(map((apiResponse: HttpInfo<void>) => apiResponse.data));
    }

    /**
     * Validate connectivity to the server
     */
    public pingWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<PingResponseBody>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.ping(_config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.pingWithHttpInfo(rsp)));
            }));
    }

    /**
     * Validate connectivity to the server
     */
    public ping(_options?: ConfigurationOptions): Observable<PingResponseBody> {
        return this.pingWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<PingResponseBody>) => apiResponse.data));
    }

    /**
     * Sent by switch firmware on boot, every ~5 minutes and after an update. Records the device by its id; the device need not be configured as a switch. A 200 also confirms a freshly installed update on the device.
     * Report a device heartbeat
     * @param PostHeartbeatRequestBody
     */
    public postDeviceHeartbeatWithHttpInfo(PostHeartbeatRequestBody: PostHeartbeatRequestBody, _options?: ConfigurationOptions): Observable<HttpInfo<void>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.postDeviceHeartbeat(PostHeartbeatRequestBody, _config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.postDeviceHeartbeatWithHttpInfo(rsp)));
            }));
    }

    /**
     * Sent by switch firmware on boot, every ~5 minutes and after an update. Records the device by its id; the device need not be configured as a switch. A 200 also confirms a freshly installed update on the device.
     * Report a device heartbeat
     * @param PostHeartbeatRequestBody
     */
    public postDeviceHeartbeat(PostHeartbeatRequestBody: PostHeartbeatRequestBody, _options?: ConfigurationOptions): Observable<void> {
        return this.postDeviceHeartbeatWithHttpInfo(PostHeartbeatRequestBody, _options).pipe(map((apiResponse: HttpInfo<void>) => apiResponse.data));
    }

    /**
     * @param PostPressRequestBody
     */
    public pressWithHttpInfo(PostPressRequestBody: PostPressRequestBody, _options?: ConfigurationOptions): Observable<HttpInfo<any>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.press(PostPressRequestBody, _config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.pressWithHttpInfo(rsp)));
            }));
    }

    /**
     * @param PostPressRequestBody
     */
    public press(PostPressRequestBody: PostPressRequestBody, _options?: ConfigurationOptions): Observable<any> {
        return this.pressWithHttpInfo(PostPressRequestBody, _options).pipe(map((apiResponse: HttpInfo<any>) => apiResponse.data));
    }

    /**
     * @param Config
     */
    public putConfigWithHttpInfo(Config: Config, _options?: ConfigurationOptions): Observable<HttpInfo<Config>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.putConfig(Config, _config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.putConfigWithHttpInfo(rsp)));
            }));
    }

    /**
     * @param Config
     */
    public putConfig(Config: Config, _options?: ConfigurationOptions): Observable<Config> {
        return this.putConfigWithHttpInfo(Config, _options).pipe(map((apiResponse: HttpInfo<Config>) => apiResponse.data));
    }

    /**
     * Pushes the latest firmware release to the device over the LAN. One update runs at a time. Poll GET on the same path for progress.
     * Update a device\'s firmware
     * @param id Device id, case-insensitive
     * @param StartUpdateRequestBody
     */
    public startDeviceUpdateWithHttpInfo(id: string, StartUpdateRequestBody: StartUpdateRequestBody, _options?: ConfigurationOptions): Observable<HttpInfo<UpdateJobView>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.startDeviceUpdate(id, StartUpdateRequestBody, _config);
        // build promise chain
        let middlewarePreObservable = from<RequestContext>(requestContextPromise);
        for (const middleware of _config.middleware) {
            middlewarePreObservable = middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => middleware.pre(ctx)));
        }

        return middlewarePreObservable.pipe(mergeMap((ctx: RequestContext) => _config.httpApi.send(ctx))).
            pipe(mergeMap((response: ResponseContext) => {
                let middlewarePostObservable = of(response);
                for (const middleware of _config.middleware.reverse()) {
                    middlewarePostObservable = middlewarePostObservable.pipe(mergeMap((rsp: ResponseContext) => middleware.post(rsp)));
                }
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.startDeviceUpdateWithHttpInfo(rsp)));
            }));
    }

    /**
     * Pushes the latest firmware release to the device over the LAN. One update runs at a time. Poll GET on the same path for progress.
     * Update a device\'s firmware
     * @param id Device id, case-insensitive
     * @param StartUpdateRequestBody
     */
    public startDeviceUpdate(id: string, StartUpdateRequestBody: StartUpdateRequestBody, _options?: ConfigurationOptions): Observable<UpdateJobView> {
        return this.startDeviceUpdateWithHttpInfo(id, StartUpdateRequestBody, _options).pipe(map((apiResponse: HttpInfo<UpdateJobView>) => apiResponse.data));
    }

}
