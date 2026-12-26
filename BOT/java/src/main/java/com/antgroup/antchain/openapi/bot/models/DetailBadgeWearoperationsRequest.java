// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class DetailBadgeWearoperationsRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标客户租户 ID，长度1至128
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 操作者 ID，长度1至128。仅原操作者可查回执
    @NameInMap("operator_id")
    @Validation(required = true)
    public String operatorId;

    // 操作号，长度1至128。未查到不代表未提交；重试写请求须用原号原参
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    public static DetailBadgeWearoperationsRequest build(java.util.Map<String, ?> map) throws Exception {
        DetailBadgeWearoperationsRequest self = new DetailBadgeWearoperationsRequest();
        return TeaModel.build(map, self);
    }

    public DetailBadgeWearoperationsRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public DetailBadgeWearoperationsRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public DetailBadgeWearoperationsRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public DetailBadgeWearoperationsRequest setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public DetailBadgeWearoperationsRequest setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

}
