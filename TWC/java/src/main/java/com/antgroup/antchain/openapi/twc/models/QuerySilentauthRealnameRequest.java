// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class QuerySilentauthRealnameRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 实名认证流程ID
    @NameInMap("flow_id")
    @Validation(required = true)
    public String flowId;

    // 来源租户ID，归属校验
    @NameInMap("src_tenant_id")
    public String srcTenantId;

    // 来源商户统一社会信用代码，归属校验
    @NameInMap("src_merchant_id")
    public String srcMerchantId;

    public static QuerySilentauthRealnameRequest build(java.util.Map<String, ?> map) throws Exception {
        QuerySilentauthRealnameRequest self = new QuerySilentauthRealnameRequest();
        return TeaModel.build(map, self);
    }

    public QuerySilentauthRealnameRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QuerySilentauthRealnameRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QuerySilentauthRealnameRequest setFlowId(String flowId) {
        this.flowId = flowId;
        return this;
    }
    public String getFlowId() {
        return this.flowId;
    }

    public QuerySilentauthRealnameRequest setSrcTenantId(String srcTenantId) {
        this.srcTenantId = srcTenantId;
        return this;
    }
    public String getSrcTenantId() {
        return this.srcTenantId;
    }

    public QuerySilentauthRealnameRequest setSrcMerchantId(String srcMerchantId) {
        this.srcMerchantId = srcMerchantId;
        return this;
    }
    public String getSrcMerchantId() {
        return this.srcMerchantId;
    }

}
