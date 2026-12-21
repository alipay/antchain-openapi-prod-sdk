// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.smartpromotion.models;

import com.aliyun.tea.*;

public class ReportAntchainAtoPromotionSubscriberdataRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 订阅方上报唯一ID，同一订阅方下全局唯一，用于幂等
    @NameInMap("report_id")
    @Validation(required = true, maxLength = 64)
    public String reportId;

    // 商户类型（行业），本期仅 EDUCATION：教育培训
    @NameInMap("merchant_type")
    @Validation(required = true, maxLength = 32)
    public String merchantType;

    // 业务类型，本期仅 AI_COMIC：AI漫剧
    @NameInMap("business_type")
    @Validation(required = true, maxLength = 32)
    public String businessType;

    // 用户手机号无盐MD5，32位小写十六进制
    @NameInMap("phone_md5")
    @Validation(required = true, maxLength = 128)
    public String phoneMd5;

    // 业务扩展参数，JSON对象字符串（扁平单层），按business_type约定key集合。AI_COMIC需含 call_time/is_connected/user_intention
    @NameInMap("business_param")
    @Validation(required = true, maxLength = 2048)
    public String businessParam;

    public static ReportAntchainAtoPromotionSubscriberdataRequest build(java.util.Map<String, ?> map) throws Exception {
        ReportAntchainAtoPromotionSubscriberdataRequest self = new ReportAntchainAtoPromotionSubscriberdataRequest();
        return TeaModel.build(map, self);
    }

    public ReportAntchainAtoPromotionSubscriberdataRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ReportAntchainAtoPromotionSubscriberdataRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ReportAntchainAtoPromotionSubscriberdataRequest setReportId(String reportId) {
        this.reportId = reportId;
        return this;
    }
    public String getReportId() {
        return this.reportId;
    }

    public ReportAntchainAtoPromotionSubscriberdataRequest setMerchantType(String merchantType) {
        this.merchantType = merchantType;
        return this;
    }
    public String getMerchantType() {
        return this.merchantType;
    }

    public ReportAntchainAtoPromotionSubscriberdataRequest setBusinessType(String businessType) {
        this.businessType = businessType;
        return this;
    }
    public String getBusinessType() {
        return this.businessType;
    }

    public ReportAntchainAtoPromotionSubscriberdataRequest setPhoneMd5(String phoneMd5) {
        this.phoneMd5 = phoneMd5;
        return this;
    }
    public String getPhoneMd5() {
        return this.phoneMd5;
    }

    public ReportAntchainAtoPromotionSubscriberdataRequest setBusinessParam(String businessParam) {
        this.businessParam = businessParam;
        return this;
    }
    public String getBusinessParam() {
        return this.businessParam;
    }

}
