// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class QueryInnerSigncapabilityRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 租户ID
    @NameInMap("tenant_id")
    @Validation(required = true)
    public String tenantId;

    // 订单ID
    @NameInMap("order_id")
    @Validation(required = true)
    public String orderId;

    // 签署流程ID
    @NameInMap("flow_id")
    public String flowId;

    // 能力编码列表，不传返回全部
    @NameInMap("capability_codes")
    public java.util.List<String> capabilityCodes;

    public static QueryInnerSigncapabilityRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryInnerSigncapabilityRequest self = new QueryInnerSigncapabilityRequest();
        return TeaModel.build(map, self);
    }

    public QueryInnerSigncapabilityRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryInnerSigncapabilityRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryInnerSigncapabilityRequest setTenantId(String tenantId) {
        this.tenantId = tenantId;
        return this;
    }
    public String getTenantId() {
        return this.tenantId;
    }

    public QueryInnerSigncapabilityRequest setOrderId(String orderId) {
        this.orderId = orderId;
        return this;
    }
    public String getOrderId() {
        return this.orderId;
    }

    public QueryInnerSigncapabilityRequest setFlowId(String flowId) {
        this.flowId = flowId;
        return this;
    }
    public String getFlowId() {
        return this.flowId;
    }

    public QueryInnerSigncapabilityRequest setCapabilityCodes(java.util.List<String> capabilityCodes) {
        this.capabilityCodes = capabilityCodes;
        return this;
    }
    public java.util.List<String> getCapabilityCodes() {
        return this.capabilityCodes;
    }

}
