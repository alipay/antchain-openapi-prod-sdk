// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.realperson.models;

import com.aliyun.tea.*;

public class QueryMobilePortabilityRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 外部请求ID，由调用方自行生成并自行保证唯一，以便问题定位。
    @NameInMap("outer_order_no")
    @Validation(required = true)
    public String outerOrderNo;

    // 手机号「支持加密」
    @NameInMap("mobile")
    @Validation(required = true)
    public String mobile;

    // 扩展参数
    @NameInMap("extern_param")
    public Long externParam;

    public static QueryMobilePortabilityRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryMobilePortabilityRequest self = new QueryMobilePortabilityRequest();
        return TeaModel.build(map, self);
    }

    public QueryMobilePortabilityRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryMobilePortabilityRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryMobilePortabilityRequest setOuterOrderNo(String outerOrderNo) {
        this.outerOrderNo = outerOrderNo;
        return this;
    }
    public String getOuterOrderNo() {
        return this.outerOrderNo;
    }

    public QueryMobilePortabilityRequest setMobile(String mobile) {
        this.mobile = mobile;
        return this;
    }
    public String getMobile() {
        return this.mobile;
    }

    public QueryMobilePortabilityRequest setExternParam(Long externParam) {
        this.externParam = externParam;
        return this;
    }
    public Long getExternParam() {
        return this.externParam;
    }

}
