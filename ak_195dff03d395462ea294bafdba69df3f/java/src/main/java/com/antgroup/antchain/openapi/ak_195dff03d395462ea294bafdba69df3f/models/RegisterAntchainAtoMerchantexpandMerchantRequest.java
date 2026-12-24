// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ak_195dff03d395462ea294bafdba69df3f.models;

import com.aliyun.tea.*;

public class RegisterAntchainAtoMerchantexpandMerchantRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 公司信息
    @NameInMap("company_info")
    @Validation(required = true)
    public CompanyInfo companyInfo;

    // 法人信息
    @NameInMap("legal_info")
    @Validation(required = true)
    public LegalInfo legalInfo;

    // 应用信息
    @NameInMap("application_info")
    public ApplicationInfo applicationInfo;

    // 进件模式 DIRECT(直连进件) AGENT(代理进件)
    @NameInMap("expand_mode")
    @Validation(required = true)
    public String expandMode;

    // expand_mode=_AGENT_ 必填
    @NameInMap("sub_tenant_id")
    public String subTenantId;

    // 京东商家控股信息
    @NameInMap("merchant_holding_info")
    public MerchantHoldingInfo merchantHoldingInfo;

    // 京东商家结算信息
    @NameInMap("merchant_settle_info")
    public MerchantSettleInfo merchantSettleInfo;

    // 支付渠道
    // ALIPAY（默认）
    // JDPAY
    // RECEIPT_COUPON（立减金金融）
    @NameInMap("pay_channel")
    public String payChannel;

    // 角色
    // MERCHANT（默认）
    // FINANCIER
    @NameInMap("role")
    public String role;

    // 商家进件时，可自行选择是否需要开通周期代扣产品，默认开通
    // false：不开通
    @NameInMap("need_withholding")
    public Boolean needWithholding;

    // 是否开通“预授权支付”,默认否
    @NameInMap("need_pre_auth_pay")
    public Boolean needPreAuthPay;

    // 京东进件参数
    // PROTOCOL_PAY	协议支付	（默认值）
    // AGGREGATE_PAY	聚合支付
    @NameInMap("product_service")
    public String productService;

    public static RegisterAntchainAtoMerchantexpandMerchantRequest build(java.util.Map<String, ?> map) throws Exception {
        RegisterAntchainAtoMerchantexpandMerchantRequest self = new RegisterAntchainAtoMerchantexpandMerchantRequest();
        return TeaModel.build(map, self);
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setCompanyInfo(CompanyInfo companyInfo) {
        this.companyInfo = companyInfo;
        return this;
    }
    public CompanyInfo getCompanyInfo() {
        return this.companyInfo;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setLegalInfo(LegalInfo legalInfo) {
        this.legalInfo = legalInfo;
        return this;
    }
    public LegalInfo getLegalInfo() {
        return this.legalInfo;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setApplicationInfo(ApplicationInfo applicationInfo) {
        this.applicationInfo = applicationInfo;
        return this;
    }
    public ApplicationInfo getApplicationInfo() {
        return this.applicationInfo;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setExpandMode(String expandMode) {
        this.expandMode = expandMode;
        return this;
    }
    public String getExpandMode() {
        return this.expandMode;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setSubTenantId(String subTenantId) {
        this.subTenantId = subTenantId;
        return this;
    }
    public String getSubTenantId() {
        return this.subTenantId;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setMerchantHoldingInfo(MerchantHoldingInfo merchantHoldingInfo) {
        this.merchantHoldingInfo = merchantHoldingInfo;
        return this;
    }
    public MerchantHoldingInfo getMerchantHoldingInfo() {
        return this.merchantHoldingInfo;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setMerchantSettleInfo(MerchantSettleInfo merchantSettleInfo) {
        this.merchantSettleInfo = merchantSettleInfo;
        return this;
    }
    public MerchantSettleInfo getMerchantSettleInfo() {
        return this.merchantSettleInfo;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setPayChannel(String payChannel) {
        this.payChannel = payChannel;
        return this;
    }
    public String getPayChannel() {
        return this.payChannel;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setRole(String role) {
        this.role = role;
        return this;
    }
    public String getRole() {
        return this.role;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setNeedWithholding(Boolean needWithholding) {
        this.needWithholding = needWithholding;
        return this;
    }
    public Boolean getNeedWithholding() {
        return this.needWithholding;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setNeedPreAuthPay(Boolean needPreAuthPay) {
        this.needPreAuthPay = needPreAuthPay;
        return this;
    }
    public Boolean getNeedPreAuthPay() {
        return this.needPreAuthPay;
    }

    public RegisterAntchainAtoMerchantexpandMerchantRequest setProductService(String productService) {
        this.productService = productService;
        return this;
    }
    public String getProductService() {
        return this.productService;
    }

}
