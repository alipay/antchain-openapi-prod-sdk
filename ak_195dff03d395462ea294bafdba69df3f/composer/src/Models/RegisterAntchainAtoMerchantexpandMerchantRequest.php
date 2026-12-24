<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\Ak_195dff03d395462ea294bafdba69df3f\Models;

use AlibabaCloud\Tea\Model;

use AntChain\Ak_195dff03d395462ea294bafdba69df3f\Models\CompanyInfo;
use AntChain\Ak_195dff03d395462ea294bafdba69df3f\Models\LegalInfo;
use AntChain\Ak_195dff03d395462ea294bafdba69df3f\Models\ApplicationInfo;
use AntChain\Ak_195dff03d395462ea294bafdba69df3f\Models\MerchantHoldingInfo;
use AntChain\Ak_195dff03d395462ea294bafdba69df3f\Models\MerchantSettleInfo;

class RegisterAntchainAtoMerchantexpandMerchantRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'companyInfo' => 'company_info',
        'legalInfo' => 'legal_info',
        'applicationInfo' => 'application_info',
        'expandMode' => 'expand_mode',
        'subTenantId' => 'sub_tenant_id',
        'merchantHoldingInfo' => 'merchant_holding_info',
        'merchantSettleInfo' => 'merchant_settle_info',
        'payChannel' => 'pay_channel',
        'role' => 'role',
        'needWithholding' => 'need_withholding',
        'needPreAuthPay' => 'need_pre_auth_pay',
        'productService' => 'product_service',
    ];
    public function validate() {
        Model::validateRequired('companyInfo', $this->companyInfo, true);
        Model::validateRequired('legalInfo', $this->legalInfo, true);
        Model::validateRequired('expandMode', $this->expandMode, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->companyInfo) {
            $res['company_info'] = null !== $this->companyInfo ? $this->companyInfo->toMap() : null;
        }
        if (null !== $this->legalInfo) {
            $res['legal_info'] = null !== $this->legalInfo ? $this->legalInfo->toMap() : null;
        }
        if (null !== $this->applicationInfo) {
            $res['application_info'] = null !== $this->applicationInfo ? $this->applicationInfo->toMap() : null;
        }
        if (null !== $this->expandMode) {
            $res['expand_mode'] = $this->expandMode;
        }
        if (null !== $this->subTenantId) {
            $res['sub_tenant_id'] = $this->subTenantId;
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
        if (null !== $this->role) {
            $res['role'] = $this->role;
        }
        if (null !== $this->needWithholding) {
            $res['need_withholding'] = $this->needWithholding;
        }
        if (null !== $this->needPreAuthPay) {
            $res['need_pre_auth_pay'] = $this->needPreAuthPay;
        }
        if (null !== $this->productService) {
            $res['product_service'] = $this->productService;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return RegisterAntchainAtoMerchantexpandMerchantRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['company_info'])){
            $model->companyInfo = CompanyInfo::fromMap($map['company_info']);
        }
        if(isset($map['legal_info'])){
            $model->legalInfo = LegalInfo::fromMap($map['legal_info']);
        }
        if(isset($map['application_info'])){
            $model->applicationInfo = ApplicationInfo::fromMap($map['application_info']);
        }
        if(isset($map['expand_mode'])){
            $model->expandMode = $map['expand_mode'];
        }
        if(isset($map['sub_tenant_id'])){
            $model->subTenantId = $map['sub_tenant_id'];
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
        if(isset($map['role'])){
            $model->role = $map['role'];
        }
        if(isset($map['need_withholding'])){
            $model->needWithholding = $map['need_withholding'];
        }
        if(isset($map['need_pre_auth_pay'])){
            $model->needPreAuthPay = $map['need_pre_auth_pay'];
        }
        if(isset($map['product_service'])){
            $model->productService = $map['product_service'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    /**
     * @var string
     */
    public $productInstanceId;

    // 公司信息
    /**
     * @var CompanyInfo
     */
    public $companyInfo;

    // 法人信息
    /**
     * @var LegalInfo
     */
    public $legalInfo;

    // 应用信息
    /**
     * @var ApplicationInfo
     */
    public $applicationInfo;

    // 进件模式 DIRECT(直连进件) AGENT(代理进件)
    /**
     * @var string
     */
    public $expandMode;

    // expand_mode=_AGENT_ 必填
    /**
     * @var string
     */
    public $subTenantId;

    // 京东商家控股信息
    /**
     * @var MerchantHoldingInfo
     */
    public $merchantHoldingInfo;

    // 京东商家结算信息
    /**
     * @var MerchantSettleInfo
     */
    public $merchantSettleInfo;

    // 支付渠道
    // ALIPAY（默认）
    // JDPAY
    // RECEIPT_COUPON（立减金金融）
    /**
     * @var string
     */
    public $payChannel;

    // 角色
    // MERCHANT（默认）
    // FINANCIER
    /**
     * @var string
     */
    public $role;

    // 商家进件时，可自行选择是否需要开通周期代扣产品，默认开通
    // false：不开通
    /**
     * @var bool
     */
    public $needWithholding;

    // 是否开通“预授权支付”,默认否
    /**
     * @var bool
     */
    public $needPreAuthPay;

    // 京东进件参数
    // PROTOCOL_PAY	协议支付	（默认值）
    // AGGREGATE_PAY	聚合支付
    /**
     * @var string
     */
    public $productService;

}
