// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class LoginBlockchainBotUcAuthRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 发送验证码返回的编号，≤64 字符
    @NameInMap("sms_verification_id")
    @Validation(required = true)
    public String smsVerificationId;

    // 6 位数字短信验证码
    @NameInMap("code")
    @Validation(required = true)
    public String code;

    // 用户同意条款版本，需与应用配置一致，≤128 字符
    @NameInMap("consent_version")
    @Validation(required = true)
    public String consentVersion;

    // 与发送验证码时传入的登录流程号一致，≤128 字符
    @NameInMap("login_flow")
    @Validation(required = true)
    public String loginFlow;

    public static LoginBlockchainBotUcAuthRequest build(java.util.Map<String, ?> map) throws Exception {
        LoginBlockchainBotUcAuthRequest self = new LoginBlockchainBotUcAuthRequest();
        return TeaModel.build(map, self);
    }

    public LoginBlockchainBotUcAuthRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public LoginBlockchainBotUcAuthRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public LoginBlockchainBotUcAuthRequest setSmsVerificationId(String smsVerificationId) {
        this.smsVerificationId = smsVerificationId;
        return this;
    }
    public String getSmsVerificationId() {
        return this.smsVerificationId;
    }

    public LoginBlockchainBotUcAuthRequest setCode(String code) {
        this.code = code;
        return this;
    }
    public String getCode() {
        return this.code;
    }

    public LoginBlockchainBotUcAuthRequest setConsentVersion(String consentVersion) {
        this.consentVersion = consentVersion;
        return this;
    }
    public String getConsentVersion() {
        return this.consentVersion;
    }

    public LoginBlockchainBotUcAuthRequest setLoginFlow(String loginFlow) {
        this.loginFlow = loginFlow;
        return this;
    }
    public String getLoginFlow() {
        return this.loginFlow;
    }

}
