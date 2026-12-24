<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class QueryRentalRiskRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'merchantId' => 'merchant_id',
        'certNo' => 'cert_no',
        'mobile' => 'mobile',
        'userName' => 'user_name',
        'flowId' => 'flow_id',
        'depositAmount' => 'deposit_amount',
    ];
    public function validate() {
        Model::validateRequired('merchantId', $this->merchantId, true);
        Model::validateRequired('certNo', $this->certNo, true);
        Model::validateRequired('mobile', $this->mobile, true);
        Model::validateRequired('userName', $this->userName, true);
        Model::validateRequired('flowId', $this->flowId, true);
        Model::validateRequired('depositAmount', $this->depositAmount, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->merchantId) {
            $res['merchant_id'] = $this->merchantId;
        }
        if (null !== $this->certNo) {
            $res['cert_no'] = $this->certNo;
        }
        if (null !== $this->mobile) {
            $res['mobile'] = $this->mobile;
        }
        if (null !== $this->userName) {
            $res['user_name'] = $this->userName;
        }
        if (null !== $this->flowId) {
            $res['flow_id'] = $this->flowId;
        }
        if (null !== $this->depositAmount) {
            $res['deposit_amount'] = $this->depositAmount;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryRentalRiskRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['merchant_id'])){
            $model->merchantId = $map['merchant_id'];
        }
        if(isset($map['cert_no'])){
            $model->certNo = $map['cert_no'];
        }
        if(isset($map['mobile'])){
            $model->mobile = $map['mobile'];
        }
        if(isset($map['user_name'])){
            $model->userName = $map['user_name'];
        }
        if(isset($map['flow_id'])){
            $model->flowId = $map['flow_id'];
        }
        if(isset($map['deposit_amount'])){
            $model->depositAmount = $map['deposit_amount'];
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

    // 商户社会统一信用代码
    /**
     * @var string
     */
    public $merchantId;

    // 身份证号，RSA 加密
    /**
     * @var string
     */
    public $certNo;

    // 手机号，RSA 加密
    /**
     * @var string
     */
    public $mobile;

    // 姓名，RSA 加密
    /**
     * @var string
     */
    public $userName;

    // 单次请求流水号，需要保证唯一
    // 长度大于6， 小于50
    /**
     * @var string
     */
    public $flowId;

    // 押金金额（分）
    /**
     * @var int
     */
    public $depositAmount;

}
