<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class QueryAuthResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'organizationId' => 'organization_id',
        'name' => 'name',
        'idNumber' => 'id_number',
        'status' => 'status',
        'failReason' => 'fail_reason',
        'validStartTime' => 'valid_start_time',
        'validEndTime' => 'valid_end_time',
        'authDownloadUrl' => 'auth_download_url',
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
        if (null !== $this->organizationId) {
            $res['organization_id'] = $this->organizationId;
        }
        if (null !== $this->name) {
            $res['name'] = $this->name;
        }
        if (null !== $this->idNumber) {
            $res['id_number'] = $this->idNumber;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->failReason) {
            $res['fail_reason'] = $this->failReason;
        }
        if (null !== $this->validStartTime) {
            $res['valid_start_time'] = $this->validStartTime;
        }
        if (null !== $this->validEndTime) {
            $res['valid_end_time'] = $this->validEndTime;
        }
        if (null !== $this->authDownloadUrl) {
            $res['auth_download_url'] = $this->authDownloadUrl;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryAuthResponse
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
        if(isset($map['organization_id'])){
            $model->organizationId = $map['organization_id'];
        }
        if(isset($map['name'])){
            $model->name = $map['name'];
        }
        if(isset($map['id_number'])){
            $model->idNumber = $map['id_number'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['fail_reason'])){
            $model->failReason = $map['fail_reason'];
        }
        if(isset($map['valid_start_time'])){
            $model->validStartTime = $map['valid_start_time'];
        }
        if(isset($map['valid_end_time'])){
            $model->validEndTime = $map['valid_end_time'];
        }
        if(isset($map['auth_download_url'])){
            $model->authDownloadUrl = $map['auth_download_url'];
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

    // 机构账号ID
    /**
     * @var string
     */
    public $organizationId;

    // 企业名称
    /**
     * @var string
     */
    public $name;

    // 统一社会信用代码
    /**
     * @var string
     */
    public $idNumber;

    // 授权状态：1 进行中、2 成功、3 失败、4 取消
    /**
     * @var int
     */
    public $status;

    // 失败原因，status 为 3 时返回
    /**
     * @var string
     */
    public $failReason;

    // 授权生效时间，格式 yyyyMMdd
    /**
     * @var string
     */
    public $validStartTime;

    // 授权失效时间，格式 yyyyMMdd
    /**
     * @var string
     */
    public $validEndTime;

    // 授权书下载链接，仅成功时返回
    /**
     * @var string
     */
    public $authDownloadUrl;

}
