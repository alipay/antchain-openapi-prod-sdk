// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class ReuseInnerMerchantexpandResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 应用信息
    @NameInMap("application_info")
    public ApplicationInfo applicationInfo;

    // 京东商户控股信息
    @NameInMap("merchant_holding_info")
    public MerchantHoldingInfo merchantHoldingInfo;

    // 京东商户结算信息
    @NameInMap("merchant_settle_info")
    public MerchantSettleInfo merchantSettleInfo;

    // 支付渠道 
    // JDPAY 
    // ALIPAY
    @NameInMap("pay_channel")
    public String payChannel;

    // 开户许可证
    @NameInMap("bank_opening_license_file")
    public FileInfo bankOpeningLicenseFile;

    // 商户和租赁平台合作协议图片
    @NameInMap("cooperation_agreement_file")
    public FileInfo cooperationAgreementFile;

    public static ReuseInnerMerchantexpandResponse build(java.util.Map<String, ?> map) throws Exception {
        ReuseInnerMerchantexpandResponse self = new ReuseInnerMerchantexpandResponse();
        return TeaModel.build(map, self);
    }

    public ReuseInnerMerchantexpandResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public ReuseInnerMerchantexpandResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public ReuseInnerMerchantexpandResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public ReuseInnerMerchantexpandResponse setApplicationInfo(ApplicationInfo applicationInfo) {
        this.applicationInfo = applicationInfo;
        return this;
    }
    public ApplicationInfo getApplicationInfo() {
        return this.applicationInfo;
    }

    public ReuseInnerMerchantexpandResponse setMerchantHoldingInfo(MerchantHoldingInfo merchantHoldingInfo) {
        this.merchantHoldingInfo = merchantHoldingInfo;
        return this;
    }
    public MerchantHoldingInfo getMerchantHoldingInfo() {
        return this.merchantHoldingInfo;
    }

    public ReuseInnerMerchantexpandResponse setMerchantSettleInfo(MerchantSettleInfo merchantSettleInfo) {
        this.merchantSettleInfo = merchantSettleInfo;
        return this;
    }
    public MerchantSettleInfo getMerchantSettleInfo() {
        return this.merchantSettleInfo;
    }

    public ReuseInnerMerchantexpandResponse setPayChannel(String payChannel) {
        this.payChannel = payChannel;
        return this;
    }
    public String getPayChannel() {
        return this.payChannel;
    }

    public ReuseInnerMerchantexpandResponse setBankOpeningLicenseFile(FileInfo bankOpeningLicenseFile) {
        this.bankOpeningLicenseFile = bankOpeningLicenseFile;
        return this;
    }
    public FileInfo getBankOpeningLicenseFile() {
        return this.bankOpeningLicenseFile;
    }

    public ReuseInnerMerchantexpandResponse setCooperationAgreementFile(FileInfo cooperationAgreementFile) {
        this.cooperationAgreementFile = cooperationAgreementFile;
        return this;
    }
    public FileInfo getCooperationAgreementFile() {
        return this.cooperationAgreementFile;
    }

}
