<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class ReportPromotionSubscriberdataRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'reportId' => 'report_id',
        'merchantType' => 'merchant_type',
        'businessType' => 'business_type',
        'phoneMd5' => 'phone_md5',
        'businessParam' => 'business_param',
    ];
    public function validate() {
        Model::validateRequired('reportId', $this->reportId, true);
        Model::validateRequired('merchantType', $this->merchantType, true);
        Model::validateRequired('businessType', $this->businessType, true);
        Model::validateRequired('phoneMd5', $this->phoneMd5, true);
        Model::validateRequired('businessParam', $this->businessParam, true);
        Model::validateMaxLength('reportId', $this->reportId, 64);
        Model::validateMaxLength('merchantType', $this->merchantType, 32);
        Model::validateMaxLength('businessType', $this->businessType, 32);
        Model::validateMaxLength('phoneMd5', $this->phoneMd5, 128);
        Model::validateMaxLength('businessParam', $this->businessParam, 2048);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->reportId) {
            $res['report_id'] = $this->reportId;
        }
        if (null !== $this->merchantType) {
            $res['merchant_type'] = $this->merchantType;
        }
        if (null !== $this->businessType) {
            $res['business_type'] = $this->businessType;
        }
        if (null !== $this->phoneMd5) {
            $res['phone_md5'] = $this->phoneMd5;
        }
        if (null !== $this->businessParam) {
            $res['business_param'] = $this->businessParam;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ReportPromotionSubscriberdataRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['report_id'])){
            $model->reportId = $map['report_id'];
        }
        if(isset($map['merchant_type'])){
            $model->merchantType = $map['merchant_type'];
        }
        if(isset($map['business_type'])){
            $model->businessType = $map['business_type'];
        }
        if(isset($map['phone_md5'])){
            $model->phoneMd5 = $map['phone_md5'];
        }
        if(isset($map['business_param'])){
            $model->businessParam = $map['business_param'];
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

    // 订阅方上报唯一ID，同一订阅方下全局唯一，用于幂等
    /**
     * @var string
     */
    public $reportId;

    // 商户类型（行业），本期仅 EDUCATION：教育培训
    /**
     * @var string
     */
    public $merchantType;

    // 业务类型，本期仅 AI_COMIC：AI漫剧
    /**
     * @var string
     */
    public $businessType;

    // 用户手机号无盐MD5，32位小写十六进制
    /**
     * @var string
     */
    public $phoneMd5;

    // 业务扩展参数，JSON对象字符串（扁平单层），按business_type约定key集合。AI_COMIC需含 call_time/is_connected/user_intention
    /**
     * @var string
     */
    public $businessParam;

}
