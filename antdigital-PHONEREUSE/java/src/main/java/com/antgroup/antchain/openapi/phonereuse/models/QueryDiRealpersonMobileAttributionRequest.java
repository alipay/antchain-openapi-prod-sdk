// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.phonereuse.models;

import com.aliyun.tea.*;

public class QueryDiRealpersonMobileAttributionRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 外部请求ID，由调用方自行生成并自行保证唯一，以便问题定位。
    @NameInMap("outer_order_no")
    @Validation(required = true)
    public String outerOrderNo;

    // 手机号
    @NameInMap("mobile")
    @Validation(required = true)
    public String mobile;

    // 运营商类型
    @NameInMap("carrier")
    public String carrier;

    // 扩展信息，预留字段
    @NameInMap("extern_param")
    public String externParam;

    public static QueryDiRealpersonMobileAttributionRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryDiRealpersonMobileAttributionRequest self = new QueryDiRealpersonMobileAttributionRequest();
        return TeaModel.build(map, self);
    }

    public QueryDiRealpersonMobileAttributionRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryDiRealpersonMobileAttributionRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryDiRealpersonMobileAttributionRequest setOuterOrderNo(String outerOrderNo) {
        this.outerOrderNo = outerOrderNo;
        return this;
    }
    public String getOuterOrderNo() {
        return this.outerOrderNo;
    }

    public QueryDiRealpersonMobileAttributionRequest setMobile(String mobile) {
        this.mobile = mobile;
        return this;
    }
    public String getMobile() {
        return this.mobile;
    }

    public QueryDiRealpersonMobileAttributionRequest setCarrier(String carrier) {
        this.carrier = carrier;
        return this;
    }
    public String getCarrier() {
        return this.carrier;
    }

    public QueryDiRealpersonMobileAttributionRequest setExternParam(String externParam) {
        this.externParam = externParam;
        return this;
    }
    public String getExternParam() {
        return this.externParam;
    }

}
