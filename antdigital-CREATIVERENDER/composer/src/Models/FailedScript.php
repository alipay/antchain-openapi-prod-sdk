<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class FailedScript extends Model {
    protected $_name = [
        'scriptIndex' => 'script_index',
        'status' => 'status',
        'errorMessage' => 'error_message',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->scriptIndex) {
            $res['script_index'] = $this->scriptIndex;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->errorMessage) {
            $res['error_message'] = $this->errorMessage;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return FailedScript
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['script_index'])){
            $model->scriptIndex = $map['script_index'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['error_message'])){
            $model->errorMessage = $map['error_message'];
        }
        return $model;
    }
    /**
     * @example 
     * @var int
     */
    public $scriptIndex;

    /**
     * @example 
     * @var string
     */
    public $status;

    /**
     * @example 
     * @var string
     */
    public $errorMessage;

}
