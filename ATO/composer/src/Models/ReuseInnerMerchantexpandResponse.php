<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

use AntChain\ATO\Models\ApplicationInfo;
use AntChain\ATO\Models\MerchantHoldingInfo;
use AntChain\ATO\Models\MerchantSettleInfo;
use AntChain\ATO\Models\FileInfo;

class ReuseInnerMerchantexpandResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'applicationInfo' => 'application_info',
        'merchantHoldingInfo' => 'merchant_holding_info',
        'merchantSettleInfo' => 'merchant_settle_info',
        'payChannel' => 'pay_channel',
        'bankOpeningLicenseFile' => 'bank_opening_license_file',
        'cooperationAgreementFile' => 'cooperation_agreement_file',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->reqMsgId) {
            $res['req_msg_id'] = $this->reqMsgId;
        }
        if (null !== $this->resultCode) {
            $res['result_code'] = $this->resultCode;
        }
        if (null !== $this->resultMsg) {
            $res['result_msg'] = $this->resultMsg;
        }
        if (null !== $this->applicationInfo) {
            $res['application_info'] = null !== $this->applicationInfo ? $this->applicationInfo->toMap() : null;
        }
        if (null !== $this->merchantHoldingInfo) {
            $res['merchant_holding_info'] = null !== $this->merchantHoldingInfo ? $this->merchantHoldingInfo->toMap() : null;
        }
        if (null !== $this->merchantSettleInfo) {
            $res['merchant_settle_info'] = null !== $this->merchantSettleInfo ? $this->merchantSettleInfo->toMap() : null;
        }
        if (null !== $this->payChannel) {
            $res['pay_channel'] = $this->payChannel;
        }
        if (null !== $this->bankOpeningLicenseFile) {
            $res['bank_opening_license_file'] = null !== $this->bankOpeningLicenseFile ? $this->bankOpeningLicenseFile->toMap() : null;
        }
        if (null !== $this->cooperationAgreementFile) {
            $res['cooperation_agreement_file'] = null !== $this->cooperationAgreementFile ? $this->cooperationAgreementFile->toMap() : null;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ReuseInnerMerchantexpandResponse
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['req_msg_id'])){
            $model->reqMsgId = $map['req_msg_id'];
        }
        if(isset($map['result_code'])){
            $model->resultCode = $map['result_code'];
        }
        if(isset($map['result_msg'])){
            $model->resultMsg = $map['result_msg'];
        }
        if(isset($map['application_info'])){
            $model->applicationInfo = ApplicationInfo::fromMap($map['application_info']);
        }
        if(isset($map['merchant_holding_info'])){
            $model->merchantHoldingInfo = MerchantHoldingInfo::fromMap($map['merchant_holding_info']);
        }
        if(isset($map['merchant_settle_info'])){
            $model->merchantSettleInfo = MerchantSettleInfo::fromMap($map['merchant_settle_info']);
        }
        if(isset($map['pay_channel'])){
            $model->payChannel = $map['pay_channel'];
        }
        if(isset($map['bank_opening_license_file'])){
            $model->bankOpeningLicenseFile = FileInfo::fromMap($map['bank_opening_license_file']);
        }
        if(isset($map['cooperation_agreement_file'])){
            $model->cooperationAgreementFile = FileInfo::fromMap($map['cooperation_agreement_file']);
        }
        return $model;
    }
    // 请求唯一ID，用于链路跟踪和问题排查
    /**
     * @var string
     */
    public $reqMsgId;

    // 结果码，一般OK表示调用成功
    /**
     * @var string
     */
    public $resultCode;

    // 异常信息的文本描述
    /**
     * @var string
     */
    public $resultMsg;

    // 应用信息
    /**
     * @var ApplicationInfo
     */
    public $applicationInfo;

    // 京东商户控股信息
    /**
     * @var MerchantHoldingInfo
     */
    public $merchantHoldingInfo;

    // 京东商户结算信息
    /**
     * @var MerchantSettleInfo
     */
    public $merchantSettleInfo;

    // 支付渠道
    // JDPAY
    // ALIPAY
    /**
     * @var string
     */
    public $payChannel;

    // 开户许可证
    /**
     * @var FileInfo
     */
    public $bankOpeningLicenseFile;

    // 商户和租赁平台合作协议图片
    /**
     * @var FileInfo
     */
    public $cooperationAgreementFile;

}
