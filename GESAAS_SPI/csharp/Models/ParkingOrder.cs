// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.GESAAS_SPI.Models
{
    // 停车缴费订单信息
    public class ParkingOrder : TeaModel {
        // 订单编码
        /// <summary>
        /// <b>Example:</b>
        /// <para>ORC1798234932684395</para>
        /// </summary>
        [NameInMap("order_no")]
        [Validation(Required=true)]
        public string OrderNo { get; set; }

        // 数据来源渠道
        /// <summary>
        /// <b>Example:</b>
        /// <para>huitingche</para>
        /// </summary>
        [NameInMap("channel")]
        [Validation(Required=true)]
        public string Channel { get; set; }

        // 车场编号
        /// <summary>
        /// <b>Example:</b>
        /// <para>1798234932684395</para>
        /// </summary>
        [NameInMap("parking_lot_code")]
        [Validation(Required=true)]
        public string ParkingLotCode { get; set; }

        // 车场类型 1-路侧 2-路外
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("parking_lot_type")]
        [Validation(Required=false)]
        public long? ParkingLotType { get; set; }

        // 车场名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>xxx地下停车场</para>
        /// </summary>
        [NameInMap("parking_lot_name")]
        [Validation(Required=true)]
        public string ParkingLotName { get; set; }

        // 实际停车位置
        /// <summary>
        /// <b>Example:</b>
        /// <para>xx市xx区xx街 x停车场</para>
        /// </summary>
        [NameInMap("parking_location")]
        [Validation(Required=false)]
        public string ParkingLocation { get; set; }

        // 车牌颜色 01.黄底黑字 02.蓝底白字 06.黑底白字07.黄绿双色66.新能源 23.白底黑字 99.其他
        /// <summary>
        /// <b>Example:</b>
        /// <para>02</para>
        /// </summary>
        [NameInMap("plate_color")]
        [Validation(Required=true)]
        public string PlateColor { get; set; }

        // 车牌号
        /// <summary>
        /// <b>Example:</b>
        /// <para>鲁B01C01</para>
        /// </summary>
        [NameInMap("plate_number")]
        [Validation(Required=true)]
        public string PlateNumber { get; set; }

        // 车牌关联手机号
        /// <summary>
        /// <b>Example:</b>
        /// <para>15770010001</para>
        /// </summary>
        [NameInMap("plate_phone")]
        [Validation(Required=false)]
        public string PlatePhone { get; set; }

        // 离场时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2026-06-10 10:09:01</para>
        /// </summary>
        [NameInMap("exit_time")]
        [Validation(Required=true)]
        public string ExitTime { get; set; }

        // 订单金额
        /// <summary>
        /// <b>Example:</b>
        /// <para>20.01</para>
        /// </summary>
        [NameInMap("order_amount")]
        [Validation(Required=true)]
        public string OrderAmount { get; set; }

        // 订单创建时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2026-06-10 10:09:01</para>
        /// </summary>
        [NameInMap("order_create_time")]
        [Validation(Required=true)]
        public string OrderCreateTime { get; set; }

        // 停车时长（分钟）
        /// <summary>
        /// <b>Example:</b>
        /// <para>32.6</para>
        /// </summary>
        [NameInMap("minutes")]
        [Validation(Required=true)]
        public string Minutes { get; set; }

        // 入场时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2026-06-10 08:09:01</para>
        /// </summary>
        [NameInMap("into_time")]
        [Validation(Required=true)]
        public string IntoTime { get; set; }

    }

}
