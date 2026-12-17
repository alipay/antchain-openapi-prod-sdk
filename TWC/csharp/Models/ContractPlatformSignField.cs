// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 平台方自动签署区信息
    public class ContractPlatformSignField : TeaModel {
        // 是否添加签署时间戳，默认不添加，时间格式如"2019-03-11 10:12:12"
        /// <summary>
        /// <b>Example:</b>
        /// <para>true, false</para>
        /// </summary>
        [NameInMap("add_sign_time")]
        [Validation(Required=false)]
        public bool? AddSignTime { get; set; }

        // 签署区顺序，默认1,且不小于1，顺序越小越先处理
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("order")]
        [Validation(Required=false)]
        public long? Order { get; set; }

        // 页码信息，当签署区signType为2时, 页码可以_-_分割, 其他情况只能是数字
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("pos_page")]
        [Validation(Required=true)]
        public string PosPage { get; set; }

        // x坐标转为字符串的值，默认空
        /// <summary>
        /// <b>Example:</b>
        /// <para>158.72531</para>
        /// </summary>
        [NameInMap("pos_x")]
        [Validation(Required=false)]
        public string PosX { get; set; }

        // y坐标转为字符串的值
        /// <summary>
        /// <b>Example:</b>
        /// <para>431.05658</para>
        /// </summary>
        [NameInMap("pos_y")]
        [Validation(Required=true)]
        public string PosY { get; set; }

        // 印章id ，如不传，则采用账号下的默认印章
        /// <summary>
        /// <b>Example:</b>
        /// <para>bcd7ffd9-5caf-4342-bd1c-02257229ccd5</para>
        /// </summary>
        [NameInMap("seal_id")]
        [Validation(Required=false)]
        public string SealId { get; set; }

        // 第三方业务流水号id，保证相同签署人、相同签约主体、相同签署顺序的任务，对应的第三方业务流水id唯一，默认空
        /// <summary>
        /// <b>Example:</b>
        /// <para>someordernumber</para>
        /// </summary>
        [NameInMap("third_order_no")]
        [Validation(Required=false)]
        public string ThirdOrderNo { get; set; }

        // 签署区宽，默认印章宽度
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("width")]
        [Validation(Required=false)]
        public string Width { get; set; }

    }

}
