// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class OperationBadgeSubtenantRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 操作号（正 int64 字符串）；与 idempotency_key 必须且只能传一个
    @NameInMap("operation_id")
    public String operationId;

    // 原幂等键（1..128字符）；与 operation_id 必须且只能传一个
    @NameInMap("idempotency_key")
    public String idempotencyKey;

    public static OperationBadgeSubtenantRequest build(java.util.Map<String, ?> map) throws Exception {
        OperationBadgeSubtenantRequest self = new OperationBadgeSubtenantRequest();
        return TeaModel.build(map, self);
    }

    public OperationBadgeSubtenantRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public OperationBadgeSubtenantRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public OperationBadgeSubtenantRequest setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public OperationBadgeSubtenantRequest setIdempotencyKey(String idempotencyKey) {
        this.idempotencyKey = idempotencyKey;
        return this;
    }
    public String getIdempotencyKey() {
        return this.idempotencyKey;
    }

}
