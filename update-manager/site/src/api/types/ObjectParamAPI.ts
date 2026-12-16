import { ResponseContext, RequestContext, HttpFile, HttpInfo } from '../http/http';
import { Configuration, ConfigurationOptions } from '../configuration'
import type { Middleware } from '../middleware';

import { ErrorDetail } from '../models/ErrorDetail';
import { ErrorModel } from '../models/ErrorModel';
import { ListUpdateConfigsResponseBody } from '../models/ListUpdateConfigsResponseBody';
import { ListUpdateablesResponseBody } from '../models/ListUpdateablesResponseBody';
import { PingResponseBody } from '../models/PingResponseBody';
import { Settings } from '../models/Settings';
import { Update } from '../models/Update';
import { UpdateConfig } from '../models/UpdateConfig';
import { UpdateConfigInput } from '../models/UpdateConfigInput';

import { ObservableDefaultApi } from "./ObservableAPI";
import { DefaultApiRequestFactory, DefaultApiResponseProcessor} from "../apis/DefaultApi";

export interface DefaultApiCreateUpdateConfigRequest {
    /**
     * 
     * @type UpdateConfig
     * @memberof DefaultApicreateUpdateConfig
     */
    UpdateConfig: UpdateConfig
}

export interface DefaultApiDeleteUpdateConfigRequest {
    /**
     * ID of the updateable entity
     * Defaults to: undefined
     * @type string
     * @memberof DefaultApideleteUpdateConfig
     */
    entity_id: string
}

export interface DefaultApiGetSettingsRequest {
}

export interface DefaultApiGetUpdateConfigRequest {
    /**
     * ID of the updateable entity
     * Defaults to: undefined
     * @type string
     * @memberof DefaultApigetUpdateConfig
     */
    entity_id: string
}

export interface DefaultApiInstallUpdateableRequest {
    /**
     * Home Assistant update entity
     * Defaults to: undefined
     * @type string
     * @memberof DefaultApiinstallUpdateable
     */
    entityId: string
}

export interface DefaultApiListUpdateConfigsRequest {
}

export interface DefaultApiListUpdateablesRequest {
}

export interface DefaultApiPingRequest {
}

export interface DefaultApiUpdateSettingsRequest {
    /**
     * 
     * @type Settings
     * @memberof DefaultApiupdateSettings
     */
    Settings: Settings
}

export interface DefaultApiUpdateUpdateConfigRequest {
    /**
     * ID of the updateable entity
     * Defaults to: undefined
     * @type string
     * @memberof DefaultApiupdateUpdateConfig
     */
    entity_id: string
    /**
     * 
     * @type UpdateConfigInput
     * @memberof DefaultApiupdateUpdateConfig
     */
    UpdateConfigInput: UpdateConfigInput
}

export class ObjectDefaultApi {
    private api: ObservableDefaultApi

    public constructor(configuration: Configuration, requestFactory?: DefaultApiRequestFactory, responseProcessor?: DefaultApiResponseProcessor) {
        this.api = new ObservableDefaultApi(configuration, requestFactory, responseProcessor);
    }

    /**
     * Create an update config
     * @param param the request object
     */
    public createUpdateConfigWithHttpInfo(param: DefaultApiCreateUpdateConfigRequest, options?: ConfigurationOptions): Promise<HttpInfo<UpdateConfig>> {
        return this.api.createUpdateConfigWithHttpInfo(param.UpdateConfig,  options).toPromise();
    }

    /**
     * Create an update config
     * @param param the request object
     */
    public createUpdateConfig(param: DefaultApiCreateUpdateConfigRequest, options?: ConfigurationOptions): Promise<UpdateConfig> {
        return this.api.createUpdateConfig(param.UpdateConfig,  options).toPromise();
    }

    /**
     * Delete an update config
     * @param param the request object
     */
    public deleteUpdateConfigWithHttpInfo(param: DefaultApiDeleteUpdateConfigRequest, options?: ConfigurationOptions): Promise<HttpInfo<void>> {
        return this.api.deleteUpdateConfigWithHttpInfo(param.entity_id,  options).toPromise();
    }

    /**
     * Delete an update config
     * @param param the request object
     */
    public deleteUpdateConfig(param: DefaultApiDeleteUpdateConfigRequest, options?: ConfigurationOptions): Promise<void> {
        return this.api.deleteUpdateConfig(param.entity_id,  options).toPromise();
    }

    /**
     * Get settings
     * @param param the request object
     */
    public getSettingsWithHttpInfo(param: DefaultApiGetSettingsRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<Settings>> {
        return this.api.getSettingsWithHttpInfo( options).toPromise();
    }

    /**
     * Get settings
     * @param param the request object
     */
    public getSettings(param: DefaultApiGetSettingsRequest = {}, options?: ConfigurationOptions): Promise<Settings> {
        return this.api.getSettings( options).toPromise();
    }

    /**
     * Get an update config
     * @param param the request object
     */
    public getUpdateConfigWithHttpInfo(param: DefaultApiGetUpdateConfigRequest, options?: ConfigurationOptions): Promise<HttpInfo<UpdateConfig>> {
        return this.api.getUpdateConfigWithHttpInfo(param.entity_id,  options).toPromise();
    }

    /**
     * Get an update config
     * @param param the request object
     */
    public getUpdateConfig(param: DefaultApiGetUpdateConfigRequest, options?: ConfigurationOptions): Promise<UpdateConfig> {
        return this.api.getUpdateConfig(param.entity_id,  options).toPromise();
    }

    /**
     * Starts the update immediately, ignoring the install style, soak and the maintenance window. Returns once Home Assistant accepted the request.
     * Install an update now
     * @param param the request object
     */
    public installUpdateableWithHttpInfo(param: DefaultApiInstallUpdateableRequest, options?: ConfigurationOptions): Promise<HttpInfo<void>> {
        return this.api.installUpdateableWithHttpInfo(param.entityId,  options).toPromise();
    }

    /**
     * Starts the update immediately, ignoring the install style, soak and the maintenance window. Returns once Home Assistant accepted the request.
     * Install an update now
     * @param param the request object
     */
    public installUpdateable(param: DefaultApiInstallUpdateableRequest, options?: ConfigurationOptions): Promise<void> {
        return this.api.installUpdateable(param.entityId,  options).toPromise();
    }

    /**
     * List update configs
     * @param param the request object
     */
    public listUpdateConfigsWithHttpInfo(param: DefaultApiListUpdateConfigsRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<ListUpdateConfigsResponseBody>> {
        return this.api.listUpdateConfigsWithHttpInfo( options).toPromise();
    }

    /**
     * List update configs
     * @param param the request object
     */
    public listUpdateConfigs(param: DefaultApiListUpdateConfigsRequest = {}, options?: ConfigurationOptions): Promise<ListUpdateConfigsResponseBody> {
        return this.api.listUpdateConfigs( options).toPromise();
    }

    /**
     * List update entities
     * @param param the request object
     */
    public listUpdateablesWithHttpInfo(param: DefaultApiListUpdateablesRequest = {}, options?: ConfigurationOptions): Promise<HttpInfo<ListUpdateablesResponseBody>> {
        return this.api.listUpdateablesWithHttpInfo( options).toPromise();
    }

    /**
     * List update entities
     * @param param the request object
     */
    public listUpdateables(param: DefaultApiListUpdateablesRequest = {}, options?: ConfigurationOptions): Promise<ListUpdateablesResponseBody> {
        return this.api.listUpdateables( options).toPromise();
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
     * Update settings
     * @param param the request object
     */
    public updateSettingsWithHttpInfo(param: DefaultApiUpdateSettingsRequest, options?: ConfigurationOptions): Promise<HttpInfo<Settings>> {
        return this.api.updateSettingsWithHttpInfo(param.Settings,  options).toPromise();
    }

    /**
     * Update settings
     * @param param the request object
     */
    public updateSettings(param: DefaultApiUpdateSettingsRequest, options?: ConfigurationOptions): Promise<Settings> {
        return this.api.updateSettings(param.Settings,  options).toPromise();
    }

    /**
     * Update an update config
     * @param param the request object
     */
    public updateUpdateConfigWithHttpInfo(param: DefaultApiUpdateUpdateConfigRequest, options?: ConfigurationOptions): Promise<HttpInfo<UpdateConfig>> {
        return this.api.updateUpdateConfigWithHttpInfo(param.entity_id, param.UpdateConfigInput,  options).toPromise();
    }

    /**
     * Update an update config
     * @param param the request object
     */
    public updateUpdateConfig(param: DefaultApiUpdateUpdateConfigRequest, options?: ConfigurationOptions): Promise<UpdateConfig> {
        return this.api.updateUpdateConfig(param.entity_id, param.UpdateConfigInput,  options).toPromise();
    }

}
