import { ResponseContext, RequestContext, HttpFile, HttpInfo } from '../http/http';
import { Configuration, PromiseConfigurationOptions, wrapOptions } from '../configuration'
import { PromiseMiddleware, Middleware, PromiseMiddlewareWrapper } from '../middleware';

import { Area } from '../models/Area';
import { Command } from '../models/Command';
import { Config } from '../models/Config';
import { ErrorDetail } from '../models/ErrorDetail';
import { ErrorModel } from '../models/ErrorModel';
import { Executable } from '../models/Executable';
import { GetSwitchMetadataResponseBody } from '../models/GetSwitchMetadataResponseBody';
import { LayoutDefinition } from '../models/LayoutDefinition';
import { ListAreasResponseBody } from '../models/ListAreasResponseBody';
import { ListExecutablesResponseBody } from '../models/ListExecutablesResponseBody';
import { PingResponseBody } from '../models/PingResponseBody';
import { PostMetadataRequestBody } from '../models/PostMetadataRequestBody';
import { PostPressRequestBody } from '../models/PostPressRequestBody';
import { SwitchV2 } from '../models/SwitchV2';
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


}



