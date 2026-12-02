// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das.models;

import com.aliyun.tea.*;

public class RegisterKyaAgentevaluationRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 评测服务编码
    @NameInMap("service_code")
    @Validation(required = true)
    public String serviceCode;

    // did
    @NameInMap("caller_did")
    @Validation(required = true)
    public String callerDid;

    public static RegisterKyaAgentevaluationRequest build(java.util.Map<String, ?> map) throws Exception {
        RegisterKyaAgentevaluationRequest self = new RegisterKyaAgentevaluationRequest();
        return TeaModel.build(map, self);
    }

    public RegisterKyaAgentevaluationRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public RegisterKyaAgentevaluationRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public RegisterKyaAgentevaluationRequest setServiceCode(String serviceCode) {
        this.serviceCode = serviceCode;
        return this;
    }
    public String getServiceCode() {
        return this.serviceCode;
    }

    public RegisterKyaAgentevaluationRequest setCallerDid(String callerDid) {
        this.callerDid = callerDid;
        return this;
    }
    public String getCallerDid() {
        return this.callerDid;
    }

}
