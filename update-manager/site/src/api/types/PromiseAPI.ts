import { ResponseContext, RequestContext, HttpFile, HttpInfo } from '../http/http';
import { Configuration, PromiseConfigurationOptions, wrapOptions } from '../configuration'
import { PromiseMiddleware, Middleware, PromiseMiddlewareWrapper } from '../middleware';

import { ErrorDetail } from '../models/ErrorDetail';
import { ErrorModel } from '../models/ErrorModel';
import { ListUpdateConfigsResponseBody } from '../models/ListUpdateConfigsResponseBody';
import { ListUpdateablesResponseBody } from '../models/ListUpdateablesResponseBody';
import { PingResponseBody } from '../models/PingResponseBody';
import { Settings } from '../models/Settings';
import { Update } from '../models/Update';
import { UpdateConfig } from '../models/UpdateConfig';
import { UpdateConfigInput } from '../models/UpdateConfigInput';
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
     * Create an update config
     * @param UpdateConfig
     */
    public createUpdateConfigWithHttpInfo(UpdateConfig: UpdateConfig, _options?: PromiseConfigurationOptions): Promise<HttpInfo<UpdateConfig>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.createUpdateConfigWithHttpInfo(UpdateConfig, observableOptions);
        return result.toPromise();
    }

    /**
     * Create an update config
     * @param UpdateConfig
     */
    public createUpdateConfig(UpdateConfig: UpdateConfig, _options?: PromiseConfigurationOptions): Promise<UpdateConfig> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.createUpdateConfig(UpdateConfig, observableOptions);
        return result.toPromise();
    }

    /**
     * Delete an update config
     * @param entity_id ID of the updateable entity
     */
    public deleteUpdateConfigWithHttpInfo(entity_id: string, _options?: PromiseConfigurationOptions): Promise<HttpInfo<void>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.deleteUpdateConfigWithHttpInfo(entity_id, observableOptions);
        return result.toPromise();
    }

    /**
     * Delete an update config
     * @param entity_id ID of the updateable entity
     */
    public deleteUpdateConfig(entity_id: string, _options?: PromiseConfigurationOptions): Promise<void> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.deleteUpdateConfig(entity_id, observableOptions);
        return result.toPromise();
    }

    /**
     * Get settings
     */
    public getSettingsWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<Settings>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getSettingsWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     * Get settings
     */
    public getSettings(_options?: PromiseConfigurationOptions): Promise<Settings> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getSettings(observableOptions);
        return result.toPromise();
    }

    /**
     * Get an update config
     * @param entity_id ID of the updateable entity
     */
    public getUpdateConfigWithHttpInfo(entity_id: string, _options?: PromiseConfigurationOptions): Promise<HttpInfo<UpdateConfig>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getUpdateConfigWithHttpInfo(entity_id, observableOptions);
        return result.toPromise();
    }

    /**
     * Get an update config
     * @param entity_id ID of the updateable entity
     */
    public getUpdateConfig(entity_id: string, _options?: PromiseConfigurationOptions): Promise<UpdateConfig> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.getUpdateConfig(entity_id, observableOptions);
        return result.toPromise();
    }

    /**
     * Starts the update immediately, ignoring the install style, soak and the maintenance window. Returns once Home Assistant accepted the request.
     * Install an update now
     * @param entityId Home Assistant update entity
     */
    public installUpdateableWithHttpInfo(entityId: string, _options?: PromiseConfigurationOptions): Promise<HttpInfo<void>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.installUpdateableWithHttpInfo(entityId, observableOptions);
        return result.toPromise();
    }

    /**
     * Starts the update immediately, ignoring the install style, soak and the maintenance window. Returns once Home Assistant accepted the request.
     * Install an update now
     * @param entityId Home Assistant update entity
     */
    public installUpdateable(entityId: string, _options?: PromiseConfigurationOptions): Promise<void> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.installUpdateable(entityId, observableOptions);
        return result.toPromise();
    }

    /**
     * List update configs
     */
    public listUpdateConfigsWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<ListUpdateConfigsResponseBody>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.listUpdateConfigsWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     * List update configs
     */
    public listUpdateConfigs(_options?: PromiseConfigurationOptions): Promise<ListUpdateConfigsResponseBody> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.listUpdateConfigs(observableOptions);
        return result.toPromise();
    }

    /**
     * List update entities
     */
    public listUpdateablesWithHttpInfo(_options?: PromiseConfigurationOptions): Promise<HttpInfo<ListUpdateablesResponseBody>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.listUpdateablesWithHttpInfo(observableOptions);
        return result.toPromise();
    }

    /**
     * List update entities
     */
    public listUpdateables(_options?: PromiseConfigurationOptions): Promise<ListUpdateablesResponseBody> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.listUpdateables(observableOptions);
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
     * Update settings
     * @param Settings
     */
    public updateSettingsWithHttpInfo(Settings: Settings, _options?: PromiseConfigurationOptions): Promise<HttpInfo<Settings>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.updateSettingsWithHttpInfo(Settings, observableOptions);
        return result.toPromise();
    }

    /**
     * Update settings
     * @param Settings
     */
    public updateSettings(Settings: Settings, _options?: PromiseConfigurationOptions): Promise<Settings> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.updateSettings(Settings, observableOptions);
        return result.toPromise();
    }

    /**
     * Update an update config
     * @param entity_id ID of the updateable entity
     * @param UpdateConfigInput
     */
    public updateUpdateConfigWithHttpInfo(entity_id: string, UpdateConfigInput: UpdateConfigInput, _options?: PromiseConfigurationOptions): Promise<HttpInfo<UpdateConfig>> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.updateUpdateConfigWithHttpInfo(entity_id, UpdateConfigInput, observableOptions);
        return result.toPromise();
    }

    /**
     * Update an update config
     * @param entity_id ID of the updateable entity
     * @param UpdateConfigInput
     */
    public updateUpdateConfig(entity_id: string, UpdateConfigInput: UpdateConfigInput, _options?: PromiseConfigurationOptions): Promise<UpdateConfig> {
        const observableOptions = wrapOptions(_options);
        const result = this.api.updateUpdateConfig(entity_id, UpdateConfigInput, observableOptions);
        return result.toPromise();
    }


}



