<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class AiDeviceResetResult extends Model {
    protected $_name = [
        'resetId' => 'reset_id',
        'status' => 'status',
        'deviceId' => 'device_id',
        'message' => 'message',
    ];
    public function validate() {
        Model::validateRequired('resetId', $this->resetId, true);
        Model::validateRequired('status', $this->status, true);
        Model::validateRequired('deviceId', $this->deviceId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->resetId) {
            $res['reset_id'] = $this->resetId;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->deviceId) {
            $res['device_id'] = $this->deviceId;
        }
        if (null !== $this->message) {
            $res['message'] = $this->message;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return AiDeviceResetResult
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['reset_id'])){
            $model->resetId = $map['reset_id'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['device_id'])){
            $model->deviceId = $map['device_id'];
        }
        if(isset($map['message'])){
            $model->message = $map['message'];
        }
        return $model;
    }
    // 重置id
    /**
     * @example 11223344556778899
     * @var string
     */
    public $resetId;

    // 终态/受理状态：CLOUD_CLEARED / PENDING_PUSH / FAILED
    /**
     * @example CLOUD_CLEARED
     * @var string
     */
    public $status;

    // 设备id
    /**
     * @example 11223344556778899
     * @var string
     */
    public $deviceId;

    // 处理信息描述
    /**
     * @example 处理信息描述
     * @var string
     */
    public $message;

}
