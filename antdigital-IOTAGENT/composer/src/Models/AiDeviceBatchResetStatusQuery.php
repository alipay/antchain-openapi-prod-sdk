<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class AiDeviceBatchResetStatusQuery extends Model {
    protected $_name = [
        'deviceId' => 'device_id',
        'resetId' => 'reset_id',
    ];
    public function validate() {
        Model::validateRequired('deviceId', $this->deviceId, true);
        Model::validateRequired('resetId', $this->resetId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->deviceId) {
            $res['device_id'] = $this->deviceId;
        }
        if (null !== $this->resetId) {
            $res['reset_id'] = $this->resetId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return AiDeviceBatchResetStatusQuery
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['device_id'])){
            $model->deviceId = $map['device_id'];
        }
        if(isset($map['reset_id'])){
            $model->resetId = $map['reset_id'];
        }
        return $model;
    }
    // 设备Id
    /**
     * @example 11223344556778899
     * @var string
     */
    public $deviceId;

    // 重置id
    /**
     * @example 重置id
     * @var string
     */
    public $resetId;

}
