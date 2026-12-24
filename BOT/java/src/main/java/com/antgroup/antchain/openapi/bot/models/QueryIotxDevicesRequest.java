// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class QueryIotxDevicesRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 个人会话凭据，≤128 字符
    @NameInMap("consumer_token")
    @Validation(required = true)
    public String consumerToken;

    // 查询单次操作回执，≤128 字符；不能与 cursor/limit 同时传
    @NameInMap("operation_id")
    public String operationId;

    // 分页游标，≤256 字符
    @NameInMap("cursor")
    public String cursor;

    // 每页数量，默认 20，最大 100
    @NameInMap("limit")
    public Long limit;

    public static QueryIotxDevicesRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryIotxDevicesRequest self = new QueryIotxDevicesRequest();
        return TeaModel.build(map, self);
    }

    public QueryIotxDevicesRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryIotxDevicesRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryIotxDevicesRequest setConsumerToken(String consumerToken) {
        this.consumerToken = consumerToken;
        return this;
    }
    public String getConsumerToken() {
        return this.consumerToken;
    }

    public QueryIotxDevicesRequest setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public QueryIotxDevicesRequest setCursor(String cursor) {
        this.cursor = cursor;
        return this;
    }
    public String getCursor() {
        return this.cursor;
    }

    public QueryIotxDevicesRequest setLimit(Long limit) {
        this.limit = limit;
        return this;
    }
    public Long getLimit() {
        return this.limit;
    }

}
