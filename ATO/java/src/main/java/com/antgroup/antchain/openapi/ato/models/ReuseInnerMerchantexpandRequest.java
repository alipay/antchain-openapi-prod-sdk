// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class ReuseInnerMerchantexpandRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 租户id
    @NameInMap("tenant_id")
    @Validation(required = true)
    public String tenantId;

    // JDPAY 京东渠道
    // ALIPAY 支付宝渠道
    @NameInMap("pay_channel")
    @Validation(required = true)
    public String payChannel;

    // traceid
    @NameInMap("trace_id")
    @Validation(required = true)
    public String traceId;

    public static ReuseInnerMerchantexpandRequest build(java.util.Map<String, ?> map) throws Exception {
        ReuseInnerMerchantexpandRequest self = new ReuseInnerMerchantexpandRequest();
        return TeaModel.build(map, self);
    }

    public ReuseInnerMerchantexpandRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ReuseInnerMerchantexpandRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ReuseInnerMerchantexpandRequest setTenantId(String tenantId) {
        this.tenantId = tenantId;
        return this;
    }
    public String getTenantId() {
        return this.tenantId;
    }

    public ReuseInnerMerchantexpandRequest setPayChannel(String payChannel) {
        this.payChannel = payChannel;
        return this;
    }
    public String getPayChannel() {
        return this.payChannel;
    }

    public ReuseInnerMerchantexpandRequest setTraceId(String traceId) {
        this.traceId = traceId;
        return this;
    }
    public String getTraceId() {
        return this.traceId;
    }

}
