<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\MEDISAAS\Models;

use AlibabaCloud\Tea\Model;

class QueryAntdigitalIntellidoctorHealthreportReportRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'userId' => 'user_id',
        'customCode' => 'custom_code',
        'reportDate' => 'report_date',
        'reportType' => 'report_type',
        'deviceId' => 'device_id',
    ];
    public function validate() {
        Model::validateRequired('userId', $this->userId, true);
        Model::validateRequired('customCode', $this->customCode, true);
        Model::validateRequired('reportDate', $this->reportDate, true);
        Model::validateRequired('reportType', $this->reportType, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->userId) {
            $res['user_id'] = $this->userId;
        }
        if (null !== $this->customCode) {
            $res['custom_code'] = $this->customCode;
        }
        if (null !== $this->reportDate) {
            $res['report_date'] = $this->reportDate;
        }
        if (null !== $this->reportType) {
            $res['report_type'] = $this->reportType;
        }
        if (null !== $this->deviceId) {
            $res['device_id'] = $this->deviceId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryAntdigitalIntellidoctorHealthreportReportRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['user_id'])){
            $model->userId = $map['user_id'];
        }
        if(isset($map['custom_code'])){
            $model->customCode = $map['custom_code'];
        }
        if(isset($map['report_date'])){
            $model->reportDate = $map['report_date'];
        }
        if(isset($map['report_type'])){
            $model->reportType = $map['report_type'];
        }
        if(isset($map['device_id'])){
            $model->deviceId = $map['device_id'];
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

    // 用户ID
    /**
     * @var string
     */
    public $userId;

    // 客户侧租户 Code
    /**
     * @var string
     */
    public $customCode;

    // 报告日期，report_type为daily:20260824;weekly:202617;monthly:202608;yearly:2026
    /**
     * @var string
     */
    public $reportDate;

    // 报告类型,日/周/月/年报:daily / weekly / monthly / yearly
    /**
     * @var string
     */
    public $reportType;

    // 设备ID
    /**
     * @var string
     */
    public $deviceId;

}
