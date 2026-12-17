<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class QueryCaResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'organizationId' => 'organization_id',
        'idNumber' => 'id_number',
        'name' => 'name',
        'certStartTime' => 'cert_start_time',
        'certEndTime' => 'cert_end_time',
        'certLevel' => 'cert_level',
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
        if (null !== $this->idNumber) {
            $res['id_number'] = $this->idNumber;
        }
        if (null !== $this->name) {
            $res['name'] = $this->name;
        }
        if (null !== $this->certStartTime) {
            $res['cert_start_time'] = $this->certStartTime;
        }
        if (null !== $this->certEndTime) {
            $res['cert_end_time'] = $this->certEndTime;
        }
        if (null !== $this->certLevel) {
            $res['cert_level'] = $this->certLevel;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryCaResponse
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
        if(isset($map['id_number'])){
            $model->idNumber = $map['id_number'];
        }
        if(isset($map['name'])){
            $model->name = $map['name'];
        }
        if(isset($map['cert_start_time'])){
            $model->certStartTime = $map['cert_start_time'];
        }
        if(isset($map['cert_end_time'])){
            $model->certEndTime = $map['cert_end_time'];
        }
        if(isset($map['cert_level'])){
            $model->certLevel = $map['cert_level'];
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

    // 统一社会信用代码
    /**
     * @var string
     */
    public $idNumber;

    // 企业名称
    /**
     * @var string
     */
    public $name;

    // 证书有效期开始时间
    /**
     * @var string
     */
    public $certStartTime;

    // 证书有效期结束时间
    /**
     * @var string
     */
    public $certEndTime;

    // 证书等级：BASIC、ADVANCED
    /**
     * @var string
     */
    public $certLevel;

}
