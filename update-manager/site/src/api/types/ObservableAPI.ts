import { ResponseContext, RequestContext, HttpFile, HttpInfo } from '../http/http';
import { Configuration, ConfigurationOptions, mergeConfiguration } from '../configuration'
import type { Middleware } from '../middleware';
import { Observable, of, from } from '../rxjsStub';
import {mergeMap, map} from  '../rxjsStub';
import { ErrorDetail } from '../models/ErrorDetail';
import { ErrorModel } from '../models/ErrorModel';
import { ListUpdateConfigsResponseBody } from '../models/ListUpdateConfigsResponseBody';
import { ListUpdateablesResponseBody } from '../models/ListUpdateablesResponseBody';
import { PingResponseBody } from '../models/PingResponseBody';
import { Settings } from '../models/Settings';
import { Update } from '../models/Update';
import { UpdateConfig } from '../models/UpdateConfig';
import { UpdateConfigInput } from '../models/UpdateConfigInput';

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
     * Create an update config
     * @param UpdateConfig
     */
    public createUpdateConfigWithHttpInfo(UpdateConfig: UpdateConfig, _options?: ConfigurationOptions): Observable<HttpInfo<UpdateConfig>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.createUpdateConfig(UpdateConfig, _config);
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
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.createUpdateConfigWithHttpInfo(rsp)));
            }));
    }

    /**
     * Create an update config
     * @param UpdateConfig
     */
    public createUpdateConfig(UpdateConfig: UpdateConfig, _options?: ConfigurationOptions): Observable<UpdateConfig> {
        return this.createUpdateConfigWithHttpInfo(UpdateConfig, _options).pipe(map((apiResponse: HttpInfo<UpdateConfig>) => apiResponse.data));
    }

    /**
     * Delete an update config
     * @param entity_id ID of the updateable entity
     */
    public deleteUpdateConfigWithHttpInfo(entity_id: string, _options?: ConfigurationOptions): Observable<HttpInfo<void>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.deleteUpdateConfig(entity_id, _config);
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
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.deleteUpdateConfigWithHttpInfo(rsp)));
            }));
    }

    /**
     * Delete an update config
     * @param entity_id ID of the updateable entity
     */
    public deleteUpdateConfig(entity_id: string, _options?: ConfigurationOptions): Observable<void> {
        return this.deleteUpdateConfigWithHttpInfo(entity_id, _options).pipe(map((apiResponse: HttpInfo<void>) => apiResponse.data));
    }

    /**
     * Get settings
     */
    public getSettingsWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<Settings>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.getSettings(_config);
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
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.getSettingsWithHttpInfo(rsp)));
            }));
    }

    /**
     * Get settings
     */
    public getSettings(_options?: ConfigurationOptions): Observable<Settings> {
        return this.getSettingsWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<Settings>) => apiResponse.data));
    }

    /**
     * Get an update config
     * @param entity_id ID of the updateable entity
     */
    public getUpdateConfigWithHttpInfo(entity_id: string, _options?: ConfigurationOptions): Observable<HttpInfo<UpdateConfig>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.getUpdateConfig(entity_id, _config);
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
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.getUpdateConfigWithHttpInfo(rsp)));
            }));
    }

    /**
     * Get an update config
     * @param entity_id ID of the updateable entity
     */
    public getUpdateConfig(entity_id: string, _options?: ConfigurationOptions): Observable<UpdateConfig> {
        return this.getUpdateConfigWithHttpInfo(entity_id, _options).pipe(map((apiResponse: HttpInfo<UpdateConfig>) => apiResponse.data));
    }

    /**
     * Starts the update immediately, ignoring the install style, soak and the maintenance window. Returns once Home Assistant accepted the request.
     * Install an update now
     * @param entityId Home Assistant update entity
     */
    public installUpdateableWithHttpInfo(entityId: string, _options?: ConfigurationOptions): Observable<HttpInfo<void>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.installUpdateable(entityId, _config);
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
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.installUpdateableWithHttpInfo(rsp)));
            }));
    }

    /**
     * Starts the update immediately, ignoring the install style, soak and the maintenance window. Returns once Home Assistant accepted the request.
     * Install an update now
     * @param entityId Home Assistant update entity
     */
    public installUpdateable(entityId: string, _options?: ConfigurationOptions): Observable<void> {
        return this.installUpdateableWithHttpInfo(entityId, _options).pipe(map((apiResponse: HttpInfo<void>) => apiResponse.data));
    }

    /**
     * List update configs
     */
    public listUpdateConfigsWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<ListUpdateConfigsResponseBody>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.listUpdateConfigs(_config);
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
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.listUpdateConfigsWithHttpInfo(rsp)));
            }));
    }

    /**
     * List update configs
     */
    public listUpdateConfigs(_options?: ConfigurationOptions): Observable<ListUpdateConfigsResponseBody> {
        return this.listUpdateConfigsWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<ListUpdateConfigsResponseBody>) => apiResponse.data));
    }

    /**
     * List update entities
     */
    public listUpdateablesWithHttpInfo(_options?: ConfigurationOptions): Observable<HttpInfo<ListUpdateablesResponseBody>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.listUpdateables(_config);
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
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.listUpdateablesWithHttpInfo(rsp)));
            }));
    }

    /**
     * List update entities
     */
    public listUpdateables(_options?: ConfigurationOptions): Observable<ListUpdateablesResponseBody> {
        return this.listUpdateablesWithHttpInfo(_options).pipe(map((apiResponse: HttpInfo<ListUpdateablesResponseBody>) => apiResponse.data));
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
     * Update settings
     * @param Settings
     */
    public updateSettingsWithHttpInfo(Settings: Settings, _options?: ConfigurationOptions): Observable<HttpInfo<Settings>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.updateSettings(Settings, _config);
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
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.updateSettingsWithHttpInfo(rsp)));
            }));
    }

    /**
     * Update settings
     * @param Settings
     */
    public updateSettings(Settings: Settings, _options?: ConfigurationOptions): Observable<Settings> {
        return this.updateSettingsWithHttpInfo(Settings, _options).pipe(map((apiResponse: HttpInfo<Settings>) => apiResponse.data));
    }

    /**
     * Update an update config
     * @param entity_id ID of the updateable entity
     * @param UpdateConfigInput
     */
    public updateUpdateConfigWithHttpInfo(entity_id: string, UpdateConfigInput: UpdateConfigInput, _options?: ConfigurationOptions): Observable<HttpInfo<UpdateConfig>> {
        const _config = mergeConfiguration(this.configuration, _options);

        const requestContextPromise = this.requestFactory.updateUpdateConfig(entity_id, UpdateConfigInput, _config);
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
                return middlewarePostObservable.pipe(map((rsp: ResponseContext) => this.responseProcessor.updateUpdateConfigWithHttpInfo(rsp)));
            }));
    }

    /**
     * Update an update config
     * @param entity_id ID of the updateable entity
     * @param UpdateConfigInput
     */
    public updateUpdateConfig(entity_id: string, UpdateConfigInput: UpdateConfigInput, _options?: ConfigurationOptions): Observable<UpdateConfig> {
        return this.updateUpdateConfigWithHttpInfo(entity_id, UpdateConfigInput, _options).pipe(map((apiResponse: HttpInfo<UpdateConfig>) => apiResponse.data));
    }

}
