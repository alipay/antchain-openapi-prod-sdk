// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class CloseAcctOrderRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 平台的统一社会信用代码，长度大于0小于等于200
    @NameInMap("platform_id")
    @Validation(required = true)
    public String platformId;

    // 签约单号，长度不可超过50
    @NameInMap("order_id")
    @Validation(required = true)
    public String orderId;

    public static CloseAcctOrderRequest build(java.util.Map<String, ?> map) throws Exception {
        CloseAcctOrderRequest self = new CloseAcctOrderRequest();
        return TeaModel.build(map, self);
    }

    public CloseAcctOrderRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CloseAcctOrderRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CloseAcctOrderRequest setPlatformId(String platformId) {
        this.platformId = platformId;
        return this;
    }
    public String getPlatformId() {
        return this.platformId;
    }

    public CloseAcctOrderRequest setOrderId(String orderId) {
        this.orderId = orderId;
        return this;
    }
    public String getOrderId() {
        return this.orderId;
    }

}
