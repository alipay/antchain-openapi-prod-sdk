<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\MEDISAAS\Models;

use AlibabaCloud\Tea\Model;

class ImportAntdigitalIntellidoctorHealthInsightsRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'customcode' => 'customcode',
        'userid' => 'userid',
        'datalist' => 'datalist',
        'deviceid' => 'deviceid',
    ];
    public function validate() {
        Model::validateRequired('customcode', $this->customcode, true);
        Model::validateRequired('userid', $this->userid, true);
        Model::validateRequired('datalist', $this->datalist, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->customcode) {
            $res['customcode'] = $this->customcode;
        }
        if (null !== $this->userid) {
            $res['userid'] = $this->userid;
        }
        if (null !== $this->datalist) {
            $res['datalist'] = $this->datalist;
        }
        if (null !== $this->deviceid) {
            $res['deviceid'] = $this->deviceid;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ImportAntdigitalIntellidoctorHealthInsightsRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['customcode'])){
            $model->customcode = $map['customcode'];
        }
        if(isset($map['userid'])){
            $model->userid = $map['userid'];
        }
        if(isset($map['datalist'])){
            $model->datalist = $map['datalist'];
        }
        if(isset($map['deviceid'])){
            $model->deviceid = $map['deviceid'];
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

    // 租户Code
    /**
     * @var string
     */
    public $customcode;

    // 终端用户ID
    /**
     * @var string
     */
    public $userid;

    // 物模型数据列表，JSON 数组字符串
    /**
     * @var string
     */
    public $datalist;

    // 设备 ID
    /**
     * @var string
     */
    public $deviceid;

}
