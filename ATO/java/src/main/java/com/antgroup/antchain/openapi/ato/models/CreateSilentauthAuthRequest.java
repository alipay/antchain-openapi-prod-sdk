// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class CreateSilentauthAuthRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 企业统一社会信用代码
    @NameInMap("merchant_id")
    @Validation(required = true)
    public String merchantId;

    // 企业名称，须与工商登记一致
    @NameInMap("merchant_name")
    @Validation(required = true)
    public String merchantName;

    // 法定代表人姓名，RSA公钥加密传输
    @NameInMap("merchant_legal_name")
    @Validation(required = true)
    public String merchantLegalName;

    // 法定代表人证件号，RSA公钥加密传输
    @NameInMap("merchant_legal_id_number")
    @Validation(required = true)
    public String merchantLegalIdNumber;

    // 授权方式：ONLINE线上电子签署、OFFLINE线下盖章回传
    @NameInMap("authorized_way")
    @Validation(required = true)
    public String authorizedWay;

    // 签署完成后的跳转地址，仅ONLINE生效
    @NameInMap("return_url")
    public String returnUrl;

    // 经办人实名认证流程ID，OFFLINE必填
    @NameInMap("user_flow_id")
    public String userFlowId;

    // 经办人手机号,如果创建的账号没有预留手机号的话,则必填,如果预留了,可不填
    @NameInMap("mobile")
    public String mobile;

    public static CreateSilentauthAuthRequest build(java.util.Map<String, ?> map) throws Exception {
        CreateSilentauthAuthRequest self = new CreateSilentauthAuthRequest();
        return TeaModel.build(map, self);
    }

    public CreateSilentauthAuthRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CreateSilentauthAuthRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CreateSilentauthAuthRequest setMerchantId(String merchantId) {
        this.merchantId = merchantId;
        return this;
    }
    public String getMerchantId() {
        return this.merchantId;
    }

    public CreateSilentauthAuthRequest setMerchantName(String merchantName) {
        this.merchantName = merchantName;
        return this;
    }
    public String getMerchantName() {
        return this.merchantName;
    }

    public CreateSilentauthAuthRequest setMerchantLegalName(String merchantLegalName) {
        this.merchantLegalName = merchantLegalName;
        return this;
    }
    public String getMerchantLegalName() {
        return this.merchantLegalName;
    }

    public CreateSilentauthAuthRequest setMerchantLegalIdNumber(String merchantLegalIdNumber) {
        this.merchantLegalIdNumber = merchantLegalIdNumber;
        return this;
    }
    public String getMerchantLegalIdNumber() {
        return this.merchantLegalIdNumber;
    }

    public CreateSilentauthAuthRequest setAuthorizedWay(String authorizedWay) {
        this.authorizedWay = authorizedWay;
        return this;
    }
    public String getAuthorizedWay() {
        return this.authorizedWay;
    }

    public CreateSilentauthAuthRequest setReturnUrl(String returnUrl) {
        this.returnUrl = returnUrl;
        return this;
    }
    public String getReturnUrl() {
        return this.returnUrl;
    }

    public CreateSilentauthAuthRequest setUserFlowId(String userFlowId) {
        this.userFlowId = userFlowId;
        return this;
    }
    public String getUserFlowId() {
        return this.userFlowId;
    }

    public CreateSilentauthAuthRequest setMobile(String mobile) {
        this.mobile = mobile;
        return this;
    }
    public String getMobile() {
        return this.mobile;
    }

}
